package main

import (
	"context"
	"encoding/json"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testPlatform(t *testing.T, data *any, status *int) *sdk.PlatformClient {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer runtime-test" {
			t.Error("missing runtime identity")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(*status)
		json.NewEncoder(w).Encode(map[string]any{"data": *data})
	}))
	t.Cleanup(s.Close)
	return sdk.NewPlatformClient(sdk.ConnectorInfo{BackendURL: s.URL, ServiceIdentifier: "imou", RuntimeToken: "runtime-test"}, s.Client())
}
func testAccessSnapshot(cfg map[string]any, token string) any {
	voucher := map[string]any{"app_id": cfg["app_id"], "app_secret": cfg["app_secret"]}
	return []any{map[string]any{"voucher": marshal(voucher), "devices": []any{map[string]any{"id": "p", "protocol_config": marshal(map[string]any{"device_serial": cfg["device_serial"], "channel_no": cfg["channel_no"]}), "voucher": marshal(map[string]any{"username": token})}}}}
}
func TestReconciliationRestartUpdateAndRemove(t *testing.T) {
	cfg := bindingTestCfg()
	var data any = testAccessSnapshot(cfg, "mqtt-one")
	status := 200
	p := testPlatform(t, &data, &status)
	h := newHandler(sdk.ConnectorInfo{})
	if e := reconcileOnce(context.Background(), p, h); e != nil {
		t.Fatal(e)
	}
	if len(h.bound) != 1 || h.tokens["p"] != "mqtt-one" {
		t.Fatal("restart did not restore binding")
	}
	cfg["channel_no"] = 2
	cfg["app_secret"] = "rotated"
	data = testAccessSnapshot(cfg, "mqtt-two")
	if e := reconcileOnce(context.Background(), p, h); e != nil {
		t.Fatal(e)
	}
	if value(h.bound["p"], "app_secret") != "rotated" || h.tokens["p"] != "mqtt-two" {
		t.Fatal("reconciliation did not rotate config/token")
	}
	data = []any{}
	if e := reconcileOnce(context.Background(), p, h); e != nil {
		t.Fatal(e)
	}
	if len(h.bound) != 0 {
		t.Fatal("explicit empty snapshot did not remove binding")
	}
}
func TestReconciliationFailurePreservesBindings(t *testing.T) {
	for _, kind := range []string{"http-error", "malformed-access-voucher", "malformed-protocol", "malformed-device-voucher", "invalid-binding", "wrong-devices-type", "null-data"} {
		t.Run(kind, func(t *testing.T) {
			h := newHandler(sdk.ConnectorInfo{})
			addTestBinding(t, h, "p", bindingTestCfg())
			before := marshal(h.bound)
			var data any = testAccessSnapshot(bindingTestCfg(), "mqtt-test")
			status := 200
			if kind == "http-error" {
				status = 500
			}
			if kind == "null-data" {
				data = nil
			}
			if list, ok := data.([]any); ok {
				a := list[0].(map[string]any)
				switch kind {
				case "malformed-access-voucher":
					a["voucher"] = "{"
				case "wrong-devices-type":
					a["devices"] = "not an array"
				default:
					d := a["devices"].([]any)[0].(map[string]any)
					switch kind {
					case "malformed-protocol":
						d["protocol_config"] = "{"
					case "malformed-device-voucher":
						d["voucher"] = "{"
					case "invalid-binding":
						d["protocol_config"] = map[string]any{"channel_no": 0}
					}
				}
			}
			p := testPlatform(t, &data, &status)
			err := reconcileOnce(context.Background(), p, h)
			if err == nil {
				t.Error("invalid snapshot accepted")
			}
			if marshal(h.bound) != before || h.tokens["p"] != "mqtt-test" {
				t.Fatal("failed snapshot changed or removed existing binding")
			}
		})
	}
}

func TestReconciliationValidatesWholeSnapshotBeforeApplying(t *testing.T) {
	h := newHandler(sdk.ConnectorInfo{})
	addTestBinding(t, h, "p", bindingTestCfg())
	before := marshal(h.bound)
	cfg := bindingTestCfg()
	cfg["channel_no"] = 8
	data := testAccessSnapshot(cfg, "mqtt-new")
	a := data.([]any)[0].(map[string]any)
	a["devices"] = append(a["devices"].([]any), map[string]any{"id": "broken", "protocol_config": "{", "voucher": marshal(map[string]any{"username": "mqtt-test"})})
	status := 200
	p := testPlatform(t, &data, &status)
	if err := reconcileOnce(context.Background(), p, h); err == nil {
		t.Fatal("partially invalid snapshot accepted")
	}
	if marshal(h.bound) != before || h.tokens["p"] != "mqtt-test" {
		t.Fatal("snapshot partially applied before failure")
	}
}

func TestReconciliationDeviceCannotOverrideAccessPoint(t *testing.T) {
	h := newHandler(sdk.ConnectorInfo{})
	cfg := bindingTestCfg()
	data := testAccessSnapshot(cfg, "mqtt-test")
	access := data.([]any)[0].(map[string]any)
	access["voucher"] = marshal(map[string]any{"app_id": "owner-app", "app_secret": "owner-secret", "alarm_enabled": true, "message_group": "group1"})
	dev := access["devices"].([]any)[0].(map[string]any)
	dev["protocol_config"] = marshal(map[string]any{"device_serial": "camera-1", "channel_no": 0, "app_id": "injected-app", "app_secret": "injected-secret", "alarm_enabled": false, "message_group": "group3"})
	status := 200
	p := testPlatform(t, &data, &status)
	err := reconcileOnce(context.Background(), p, h)
	if err != nil {
		return
	}
	bound := h.bound["p"]
	if value(bound, "app_id") != "owner-app" || value(bound, "app_secret") != "owner-secret" || !boolValue(bound, "alarm_enabled") || value(bound, "message_group") != "group1" {
		t.Fatal("device protocol config overrode access point authority")
	}
}
func TestReconciliationRejectsConflictingCohortAtomically(t *testing.T) {
	for _, field := range []string{"app_secret", "message_group"} {
		t.Run(field, func(t *testing.T) {
			h := newHandler(sdk.ConnectorInfo{})
			addTestBinding(t, h, "p", bindingTestCfg())
			before := marshal(h.bound)
			a := bindingTestCfg()
			a["alarm_enabled"] = true
			a["message_group"] = "group1"
			b := clone(a)
			if field == "app_secret" {
				b[field] = "conflict"
			} else {
				b[field] = "group2"
			}
			one := testAccessSnapshot(a, "mqtt-test").([]any)[0].(map[string]any)
			two := testAccessSnapshot(b, "mqtt-test").([]any)[0].(map[string]any)
			one["voucher"] = marshal(a)
			two["voucher"] = marshal(b)
			two["devices"].([]any)[0].(map[string]any)["id"] = "second"
			var data any = []any{one, two}
			status := 200
			p := testPlatform(t, &data, &status)
			if e := reconcileOnce(context.Background(), p, h); e == nil {
				t.Fatal("conflicting full snapshot accepted")
			}
			if marshal(h.bound) != before {
				t.Fatal("conflicting snapshot changed prior bindings")
			}
		})
	}
}
