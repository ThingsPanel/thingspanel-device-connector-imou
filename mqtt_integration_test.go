package main

import (
	"context"
	"encoding/json"
	"errors"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"os"
	"strings"
	"testing"
	"time"
)

// Enabled only with an isolated broker; never point this at a shared or production broker.
func TestIsolatedMQTTAlarmDelivery(t *testing.T) {
	broker := os.Getenv("IMOU_QA_MQTT_BROKER")
	if broker == "" {
		t.Skip("isolated MQTT broker not configured")
	}
	received := make(chan []byte, 8)
	opts := mqtt.NewClientOptions().AddBroker(broker).SetClientID("imou-qa-observer").SetConnectTimeout(3 * time.Second).SetAutoReconnect(false)
	observer := mqtt.NewClient(opts)
	tok := observer.Connect()
	if !tok.WaitTimeout(4*time.Second) || tok.Error() != nil {
		t.Fatal("isolated observer connection failed")
	}
	defer observer.Disconnect(100)
	tok = observer.Subscribe("devices/telemetry", 1, func(_ mqtt.Client, m mqtt.Message) { received <- append([]byte(nil), m.Payload()...) })
	if !tok.WaitTimeout(3*time.Second) || tok.Error() != nil {
		t.Fatal("observer subscription failed")
	}
	h := newHandler(sdk.ConnectorInfo{MQTTBroker: broker})
	defer h.close()
	cfg := bindingTestCfg()
	cfg["alarm_enabled"] = true
	addTestBinding(t, h, "qa-device", cfg)
	client := &fakeEventClient{batch: ImouPullBatch{Messages: []ImouMessage{{MsgID: "mqtt-qa-msg", MsgType: "alarm", MsgBody: json.RawMessage(`{"did":"camera-1","cid":0,"msgType":"videoMotion","time":1706511734,"picUrl":"https://synthetic.invalid/?secret=omit"}`)}}, Count: 1}}
	account := accountKey(cfg)
	fail := true
	ecfg := EventConsumerConfig{AppID: value(cfg, "app_id"), Group: "group1", StateDir: t.TempDir(), Client: client, Bound: func(e ImouEvent) bool { return len(h.eventTargets(account, e)) > 0 }, Deliver: func(ctx context.Context, e ImouEvent) error {
		if fail {
			return errors.New("synthetic unavailable delivery")
		}
		return h.deliverEvent(ctx, account, e)
	}}
	c, err := NewEventConsumer(ecfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if c.PollOnce(context.Background()) == nil || client.commits != 0 {
		t.Fatal("failed event delivery advanced offset")
	}
	fail = false
	if err = c.PollOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if client.commits != 1 || client.pulls != 1 {
		t.Fatal("pending message was replaced or not committed")
	}
	select {
	case raw := <-received:
		var payload map[string]any
		if json.Unmarshal(raw, &payload) != nil || payload["imou_alarm"] != true || payload["imou_channel_no"] != float64(0) {
			t.Fatal("unexpected telemetry shape")
		}
		if strings.Contains(string(raw), "secret") || strings.Contains(string(raw), "http") {
			t.Fatal("sensitive URL reached broker")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("telemetry not received from isolated broker")
	}
	_ = c.Close()
	c, err = NewEventConsumer(ecfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.PollOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-received:
		t.Fatal("restart redelivered deduplicated message")
	default:
	}
	if err = h.OnDeviceDelete(context.Background(), sdk.DeviceDeleteRequest{DeviceID: "qa-device"}); err != nil {
		t.Fatal(err)
	}
	client.batch.Messages[0].MsgID = "unbound-msg"
	before := client.commits
	if c.PollOnce(context.Background()) == nil || client.commits != before {
		t.Fatal("unbound event was committed")
	}
}
