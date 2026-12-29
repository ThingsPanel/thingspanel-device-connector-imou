package main

import (
	"context"
	"encoding/json"
	"errors"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeCloud struct {
	devices []ImouDevice
	hls     func(context.Context, string, string, int) (string, error)
	calls   int
}

func (f *fakeCloud) Devices(context.Context) ([]ImouDevice, error) { return f.devices, nil }
func (f *fakeCloud) HLS(ctx context.Context, d, ch string, q int) (string, error) {
	f.calls++
	if f.hls != nil {
		return f.hls(ctx, d, ch, q)
	}
	return "https://synthetic.invalid/stream.m3u8?signature=private", nil
}
func bindingTestCfg() map[string]any {
	return map[string]any{"app_id": "synthetic-app", "app_secret": "synthetic-secret", "device_serial": "camera-1", "channel_no": 0}
}
func addTestBinding(t *testing.T, h *handler, id string, cfg map[string]any) {
	t.Helper()
	if e := h.OnDeviceAdd(context.Background(), sdk.DeviceAddRequest{DeviceID: id, DeviceConfig: cfg, AccessToken: "mqtt-test"}); e != nil {
		t.Fatal(e)
	}
}
func queryTestRequest(id string) sdk.CommandRequest {
	return sdk.CommandRequest{DeviceID: id, Command: map[string]any{"method": "query", "params": map[string]any{"key": "stream_url"}}}
}
func TestBindingLifecycleAndCredentialIsolation(t *testing.T) {
	h := newHandler(sdk.ConnectorInfo{})
	cfg := bindingTestCfg()
	addTestBinding(t, h, "p1", cfg)
	cfg["app_secret"] = "caller-mutation"
	if value(h.bound["p1"], "app_secret") != "synthetic-secret" {
		t.Fatal("binding shares caller map")
	}
	built := 0
	h.factory = func(a, s string) (cloudAPI, error) { built++; return &fakeCloud{}, nil }
	old, _ := h.api(h.bound["p1"])
	same, _ := h.api(h.bound["p1"])
	if old != same || built != 1 {
		t.Fatal("same account not cached")
	}
	next := bindingTestCfg()
	next["app_secret"] = "rotated"
	next["channel_no"] = 1
	if e := h.OnConfigUpdate(context.Background(), sdk.ConfigUpdateRequest{DeviceID: "p1", DeviceConfig: next}); e != nil {
		t.Fatal(e)
	}
	other, _ := h.api(next)
	if old == other || built != 2 {
		t.Fatal("rotated credentials reuse old client")
	}
	bad := bindingTestCfg()
	delete(bad, "channel_no")
	if h.OnConfigUpdate(context.Background(), sdk.ConfigUpdateRequest{DeviceID: "p1", DeviceConfig: bad}) == nil {
		t.Fatal("invalid update accepted")
	}
	if value(h.bound["p1"], "app_secret") != "rotated" {
		t.Fatal("invalid update changed binding")
	}
	if e := h.OnDeviceDelete(context.Background(), sdk.DeviceDeleteRequest{DeviceID: "p1"}); e != nil {
		t.Fatal(e)
	}
	if len(h.bound) != 0 || len(h.tokens) != 0 || len(h.clients) != 0 {
		t.Fatal("unbind left state")
	}
	if _, e := h.OnCommand(context.Background(), queryTestRequest("p1")); e == nil {
		t.Fatal("unbound query accepted")
	}
}
func TestOnDemandQueryKeepsURLTransient(t *testing.T) {
	h := newHandler(sdk.ConnectorInfo{})
	f := &fakeCloud{}
	h.factory = func(string, string) (cloudAPI, error) { return f, nil }
	addTestBinding(t, h, "p", bindingTestCfg())
	if f.calls != 0 {
		t.Fatal("binding fetched play URL")
	}
	stateBefore := marshal(h.bound)
	for i := 0; i < 2; i++ {
		r, e := h.OnCommand(context.Background(), queryTestRequest("p"))
		if e != nil || !r.OK || !strings.Contains(r.Message, "imou_play_url_hls") {
			t.Fatal("query", e)
		}
	}
	if f.calls != 2 {
		t.Fatal("play URL cached")
	}
	if marshal(h.bound) != stateBefore || strings.Contains(marshal(h.bound), "signature") || len(h.clients) != 0 {
		t.Fatal("query persisted or published URL")
	}
	r, e := h.OnCommand(context.Background(), sdk.CommandRequest{DeviceID: "p", Command: map[string]any{"query": "state"}})
	if e != nil || strings.Contains(r.Message, "url") || f.calls != 2 {
		t.Fatal("state query fetched media")
	}
	if _, e = h.OnCommand(context.Background(), sdk.CommandRequest{DeviceID: "p", Command: map[string]any{"method": "ptz"}}); e == nil {
		t.Fatal("unsupported command accepted")
	}
}
func TestUnbindOrUpdateDuringPlayQuery(t *testing.T) {
	for _, op := range []string{"unbind", "update"} {
		t.Run(op, func(t *testing.T) {
			h := newHandler(sdk.ConnectorInfo{})
			entered, resume := make(chan struct{}), make(chan struct{})
			f := &fakeCloud{hls: func(context.Context, string, string, int) (string, error) {
				close(entered)
				<-resume
				return "https://synthetic.invalid/private", nil
			}}
			h.factory = func(string, string) (cloudAPI, error) { return f, nil }
			addTestBinding(t, h, "p", bindingTestCfg())
			done := make(chan error, 1)
			go func() {
				r, e := h.OnCommand(context.Background(), queryTestRequest("p"))
				if r.OK {
					done <- errors.New("stale URL returned")
					return
				}
				done <- e
			}()
			<-entered
			if op == "unbind" {
				h.OnDeviceDelete(context.Background(), sdk.DeviceDeleteRequest{DeviceID: "p"})
			} else {
				cfg := bindingTestCfg()
				cfg["channel_no"] = 2
				h.OnConfigUpdate(context.Background(), sdk.ConfigUpdateRequest{DeviceID: "p", DeviceConfig: cfg})
			}
			close(resume)
			if e := <-done; e == nil {
				t.Fatal("stale request accepted")
			}
		})
	}
}
func TestDiscoveryPaginationAndAccountChannelIsolation(t *testing.T) {
	h := newHandler(sdk.ConnectorInfo{})
	h.factory = func(a, s string) (cloudAPI, error) {
		return &fakeCloud{devices: []ImouDevice{{DeviceID: "d", Name: a, Channels: []ImouChannel{{ChannelID: 0}, {ChannelID: 1}}}}}, nil
	}
	for _, account := range []string{"a", "b"} {
		v := marshal(map[string]any{"app_id": account, "app_secret": "s"})
		r, e := h.ListDevices(context.Background(), sdk.DeviceListRequest{Voucher: v, Page: 2, PageSize: 1})
		if e != nil || r.Total != 2 || len(r.List) != 1 || !strings.HasPrefix(r.List[0].DeviceName, account) {
			t.Fatal("pagination/isolation", e)
		}
		var cfg map[string]any
		if json.Unmarshal([]byte(r.List[0].ProtocolConfig), &cfg) != nil {
			t.Fatal("protocol config")
		}
		if _, ok := cfg["app_secret"]; ok {
			t.Fatal("discovery leaked credentials")
		}
		empty, e := h.ListDevices(context.Background(), sdk.DeviceListRequest{Voucher: v, Page: 1000, PageSize: 1})
		if e != nil || len(empty.List) != 0 || empty.Total != 2 {
			t.Fatal("past last page")
		}
	}
	a := bindingTestCfg()
	a["alarm_enabled"] = true
	b := clone(a)
	b["app_id"] = "other"
	c := clone(a)
	c["channel_no"] = 1
	addTestBinding(t, h, "a", a)
	addTestBinding(t, h, "b", b)
	addTestBinding(t, h, "c", c)
	ids := h.eventTargets(accountKey(a), ImouEvent{DeviceID: "camera-1", ChannelID: "0"})
	if len(ids) != 1 || ids[0] != "a" {
		t.Fatal("events crossed account or channel")
	}
}
func TestNoStoreHTTPHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/command", strings.NewReader(`{}`))
	noStore(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"imou_play_url_hls":"synthetic"}`)) })).ServeHTTP(w, r)
	if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Pragma") != "no-cache" {
		t.Fatal("play response cache allowed")
	}
}

func TestDiscoveryIdentityIncludesAppButNotSecret(t *testing.T) {
	h := newHandler(sdk.ConnectorInfo{})
	h.factory = func(string, string) (cloudAPI, error) {
		return &fakeCloud{devices: []ImouDevice{{DeviceID: "same-camera", Channels: []ImouChannel{{ChannelID: 0}}}}}, nil
	}
	number := func(app, secret string) string {
		t.Helper()
		r, e := h.ListDevices(context.Background(), sdk.DeviceListRequest{Voucher: marshal(map[string]any{"app_id": app, "app_secret": secret})})
		if e != nil || len(r.List) != 1 {
			t.Fatalf("discovery: %v", e)
		}
		return r.List[0].DeviceNumber
	}
	a := number("app-a", "first")
	if a == number("app-b", "first") {
		t.Fatal("cross-app same camera/channel collided")
	}
	if a != number("app-a", "rotated") {
		t.Fatal("secret rotation changed stable device identity")
	}
}
func TestBindingCohortRejectsMixedSecretsAndGroups(t *testing.T) {
	for _, field := range []string{"app_secret", "message_group"} {
		t.Run(field, func(t *testing.T) {
			h := newHandler(sdk.ConnectorInfo{})
			a := bindingTestCfg()
			a["alarm_enabled"] = true
			a["message_group"] = "group1"
			addTestBinding(t, h, "one", a)
			b := clone(a)
			if field == "app_secret" {
				b[field] = "different"
			} else {
				b[field] = "group2"
			}
			if e := h.OnDeviceAdd(context.Background(), sdk.DeviceAddRequest{DeviceID: "two", DeviceConfig: b, AccessToken: "mqtt"}); e == nil {
				t.Fatal("conflicting cohort add accepted")
			}
			if len(h.bound) != 1 {
				t.Fatal("rejected cohort mutated bindings")
			}
			addTestBinding(t, h, "two", a)
			if e := h.OnConfigUpdate(context.Background(), sdk.ConfigUpdateRequest{DeviceID: "two", DeviceConfig: b}); e == nil {
				t.Fatal("conflicting cohort update accepted")
			}
			if !sameConfig(h.bound["two"], a) {
				t.Fatal("rejected update changed binding")
			}
		})
	}
}
func TestSameDeviceSecretReplacementExcludesItself(t *testing.T) {
	h := newHandler(sdk.ConnectorInfo{})
	a := bindingTestCfg()
	addTestBinding(t, h, "one", a)
	b := clone(a)
	b["app_secret"] = "rotated"
	if e := h.OnDeviceAdd(context.Background(), sdk.DeviceAddRequest{DeviceID: "one", DeviceConfig: b, AccessToken: "rotated-mqtt"}); e != nil {
		t.Fatalf("same binding replacement denied: %v", e)
	}
	if value(h.bound["one"], "app_secret") != "rotated" {
		t.Fatal("replacement not applied")
	}
	addTestBinding(t, h, "two", b)
	if e := h.OnDeviceAdd(context.Background(), sdk.DeviceAddRequest{DeviceID: "one", DeviceConfig: a, AccessToken: "old-mqtt"}); e == nil {
		t.Fatal("mixed credential replacement accepted")
	}
	if h.tokens["one"] != "rotated-mqtt" {
		t.Fatal("rejected replacement changed token")
	}
}
