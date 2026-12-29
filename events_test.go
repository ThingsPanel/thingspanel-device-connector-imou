package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
)

type fakeEventClient struct {
	batch          ImouPullBatch
	pulls, commits int
	commitErr      error
}

func (f *fakeEventClient) PullMessages(context.Context, string, int) (ImouPullBatch, error) {
	f.pulls++
	return f.batch, nil
}
func (f *fakeEventClient) CommitOffset(context.Context, string) error {
	f.commits++
	return f.commitErr
}
func eventFixture() ImouMessage {
	return ImouMessage{MsgID: "msg-1", MsgType: "alarm", MsgBody: json.RawMessage(`{"did":"DEVICE","cid":0,"msgType":"videoMotion","time":1475052555,"token":"secret","picUrl":"https://secret.invalid/signed"}`)}
}
func TestEventRetryRestartAndPrivacy(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	f := &fakeEventClient{batch: ImouPullBatch{Count: 1, Messages: []ImouMessage{eventFixture()}, OffsetReset: true}}
	calls := 0
	fail := true
	c := EventConsumerConfig{AppID: "app", Group: "group1", StateDir: dir, Client: f, Bound: func(ImouEvent) bool { return true }, Deliver: func(context.Context, ImouEvent) error {
		calls++
		if fail {
			return errors.New("fail")
		}
		return nil
	}}
	e, err := NewEventConsumer(c)
	if err != nil {
		t.Fatal(err)
	}
	if e.PollOnce(ctx) == nil || f.commits != 0 {
		t.Fatal("failed delivery committed")
	}
	fail = false
	f.commitErr = errors.New("network")
	if e.PollOnce(ctx) == nil {
		t.Fatal("commit failure hidden")
	}
	if f.pulls != 1 {
		t.Fatal("pending batch was overwritten")
	}
	f.commitErr = nil
	if err = e.PollOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || f.pulls != 1 {
		t.Fatal(calls, f.pulls)
	}
	if !e.Status().OffsetReset {
		t.Fatal("offset reset not visible")
	}
	e.Close()
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		b, _ := os.ReadFile(dir + "/" + entry.Name())
		if strings.Contains(string(b), "secret") || strings.Contains(string(b), "DEVICE") || strings.Contains(string(b), "msg-1") {
			t.Fatal("sensitive event persisted")
		}
	}
	e, err = NewEventConsumer(c)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err = e.PollOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("restart redelivered acknowledged message")
	}
}
func TestEventBindingAndLease(t *testing.T) {
	f := &fakeEventClient{batch: ImouPullBatch{Count: 1, Messages: []ImouMessage{eventFixture()}}}
	c := EventConsumerConfig{AppID: "app", Group: "group1", StateDir: t.TempDir(), Client: f, Bound: func(ImouEvent) bool { return false }, Deliver: func(context.Context, ImouEvent) error { t.Fatal("unbound delivered"); return nil }}
	e, err := NewEventConsumer(c)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if _, err = NewEventConsumer(c); err == nil {
		t.Fatal("duplicate consumer allowed")
	}
	if e.PollOnce(context.Background()) == nil || f.commits != 0 {
		t.Fatal("unbound event committed")
	}
}
func TestEventIoTAndMalformed(t *testing.T) {
	m := eventFixture()
	m.MsgBody = json.RawMessage(`{"did":"DEVICE","channelId":"0","msgType":"iotEvent","alarmId":"a","utcTime":"20250901T115200","content":{"event":"33000"}}`)
	e, err := parseImouEvent(m)
	if err != nil || e.AlarmName != "33000" || e.ChannelID != "0" {
		t.Fatal(e, err)
	}
	m.MsgBody = json.RawMessage(`{"did":"DEVICE","cid":0}`)
	if _, err = parseImouEvent(m); err == nil {
		t.Fatal("malformed accepted")
	}
}

func TestEventBatchValidationAndClose(t *testing.T) {
	for _, b := range []ImouPullBatch{{Count: 1}, {Count: 0, Messages: []ImouMessage{eventFixture()}}, {Count: -1}, {Count: 501}} {
		f := &fakeEventClient{batch: b}
		e, err := NewEventConsumer(EventConsumerConfig{AppID: "a", Group: "group1", StateDir: t.TempDir(), Client: f, Bound: func(ImouEvent) bool { return true }, Deliver: func(context.Context, ImouEvent) error { t.Fatal("invalid batch delivered"); return nil }})
		if err != nil {
			t.Fatal(err)
		}
		if e.PollOnce(context.Background()) == nil || f.commits != 0 {
			t.Fatal("invalid batch accepted")
		}
		e.Close()
		if e.PollOnce(context.Background()) == nil {
			t.Fatal("closed consumer pulled")
		}
	}
	f := &fakeEventClient{}
	e, err := NewEventConsumer(EventConsumerConfig{AppID: "a", Group: "group1", StateDir: t.TempDir(), Client: f, Bound: func(ImouEvent) bool { return true }, Deliver: func(context.Context, ImouEvent) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err = e.PollOnce(context.Background()); err != nil || f.commits != 0 {
		t.Fatal("empty batch committed", err)
	}
}
func TestEventBindingChangesBeforeCommit(t *testing.T) {
	f := &fakeEventClient{batch: ImouPullBatch{Count: 1, Messages: []ImouMessage{eventFixture()}}}
	bound := true
	e, err := NewEventConsumer(EventConsumerConfig{AppID: "a", Group: "group1", StateDir: t.TempDir(), Client: f, Bound: func(ImouEvent) bool { return bound }, Deliver: func(context.Context, ImouEvent) error { bound = false; return nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if e.PollOnce(context.Background()) == nil || f.commits != 0 {
		t.Fatal("changed binding committed")
	}
}
func TestEventStateFailClosedAndGrowth(t *testing.T) {
	c := EventConsumerConfig{AppID: "a", Group: "group1", StateDir: t.TempDir(), Client: &fakeEventClient{batch: ImouPullBatch{Count: 1, Messages: []ImouMessage{eventFixture()}}}, Bound: func(ImouEvent) bool { return true }, Deliver: func(context.Context, ImouEvent) error { t.Fatal("full dedup delivered"); return nil }}
	e, err := NewEventConsumer(c)
	if err != nil {
		t.Fatal(err)
	}
	path := e.path
	for i := 0; i < maxEventDedupEntries; i++ {
		e.seen[strconv.Itoa(i)] = true
	}
	if e.PollOnce(context.Background()) == nil {
		t.Fatal("dedup grew unbounded")
	}
	e.Close()
	for _, raw := range []string{"null", `{"not-a-hash":true}`, `{"0000000000000000000000000000000000000000000000000000000000000000":false}`} {
		if err = os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if next, er := NewEventConsumer(c); er == nil {
			next.Close()
			t.Fatal("invalid state accepted", raw)
		}
	}
}

func TestEventApplicationMismatch(t *testing.T) {
	m := eventFixture()
	m.MsgBody = json.RawMessage(`{"appId":"other","did":"DEVICE","cid":0,"msgType":"videoMotion","utcTime":1475052555}`)
	f := &fakeEventClient{batch: ImouPullBatch{Count: 1, Messages: []ImouMessage{m}}}
	e, err := NewEventConsumer(EventConsumerConfig{AppID: "a", Group: "group1", StateDir: t.TempDir(), Client: f, Bound: func(ImouEvent) bool { return true }, Deliver: func(context.Context, ImouEvent) error { t.Fatal("cross app delivered"); return nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if e.PollOnce(context.Background()) == nil || f.commits != 0 {
		t.Fatal("cross app accepted")
	}
}

func TestEventChannelTelemetryInteger(t *testing.T) {
	e, err := parseImouEvent(eventFixture())
	if err != nil {
		t.Fatal(err)
	}
	channel, ok := e.Telemetry()["imou_channel_no"].(int)
	if !ok || channel != 0 {
		t.Fatalf("channel must be int zero, got %T %v", e.Telemetry()["imou_channel_no"], channel)
	}
	for _, id := range []string{"-1", "x", "1.0", "", "999999999999999999999999999999"} {
		m := eventFixture()
		body := map[string]any{"did": "DEVICE", "channelId": id, "msgType": "videoMotion", "utcTime": 1475052555}
		m.MsgBody, _ = json.Marshal(body)
		if _, err = parseImouEvent(m); err == nil {
			t.Fatal("invalid channel accepted", id)
		}
	}
}
