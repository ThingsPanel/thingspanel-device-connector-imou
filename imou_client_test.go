package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func mockImou(t *testing.T, fn func(string, map[string]any) any) *ImouClient {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Params map[string]any `json:"params"`
			System map[string]any `json:"system"`
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			t.Error("invalid request")
		}
		if q.System["appId"] != "synthetic-app" || q.System["sign"] == "" {
			t.Error("missing signed system")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(fn(strings.TrimPrefix(r.URL.Path, "/"), q.Params))
	}))
	t.Cleanup(s.Close)
	c, _ := NewImouClient("synthetic-app", "synthetic-secret")
	c.baseURL = s.URL
	c.http = s.Client()
	return c
}
func okImou(data any) any { return map[string]any{"result": map[string]any{"code": "0", "data": data}} }
func TestImouRefreshPaginationAndManualCommit(t *testing.T) {
	tokens, pulls, commits, pages := 0, 0, 0, 0
	c := mockImou(t, func(m string, p map[string]any) any {
		switch m {
		case "accessToken":
			tokens++
			return okImou(map[string]any{"accessToken": fmt.Sprint("synthetic-", tokens), "expireTime": 3600})
		case "deviceList":
			pages++
			if pages == 1 {
				return map[string]any{"result": map[string]any{"code": "TK1002", "msg": "secret must never appear"}}
			}
			if p["queryRange"] == "1-100" {
				ds := []ImouDevice{}
				for i := 0; i < 100; i++ {
					ds = append(ds, ImouDevice{DeviceID: fmt.Sprint(i), Channels: []ImouChannel{{ChannelID: 0}}})
				}
				return okImou(map[string]any{"devices": ds})
			}
			if p["queryRange"] != "101-200" {
				t.Error("wrong range")
			}
			return okImou(map[string]any{"devices": []ImouDevice{{DeviceID: "last"}}})
		case "pullMessages":
			pulls++
			if p["autoCommit"] != false {
				t.Error("auto commit must be JSON false")
			}
			return okImou(map[string]any{"messages": []any{map[string]any{"msgId": "m1", "msgType": "alarm", "msgBody": map[string]any{"deviceId": "d1"}}}, "count": 1})
		case "commitOffset":
			commits++
			return okImou(map[string]any{})
		}
		t.Error("unexpected method", m)
		return nil
	})
	ds, err := c.Devices(context.Background())
	if err != nil || len(ds) != 101 || tokens != 2 {
		t.Fatalf("devices=%d token calls=%d err=%v", len(ds), tokens, err)
	}
	b, err := c.PullMessages(context.Background(), "group1", 5)
	if err != nil || len(b.Messages) != 1 || pulls != 1 || commits != 0 {
		t.Fatal("pull", err)
	}
	if err = c.CommitOffset(context.Background(), "group1"); err != nil || commits != 1 {
		t.Fatal("commit", err)
	}
}
func TestImouHLSOnDemand(t *testing.T) {
	gets, binds := 0, 0
	c := mockImou(t, func(m string, p map[string]any) any {
		switch m {
		case "accessToken":
			return okImou(map[string]any{"accessToken": "test", "expireTime": 3600})
		case "getLiveStreamInfo":
			gets++
			if gets == 1 {
				return map[string]any{"result": map[string]any{"code": "LV1002"}}
			}
			return okImou(map[string]any{"streams": []any{map[string]any{"streamId": 0, "status": "1", "hls": "http://synthetic.invalid/a.m3u8"}, map[string]any{"streamId": 0, "status": "1", "hls": "https://synthetic.invalid/a.m3u8?signature=test"}}})
		case "bindDeviceLive":
			binds++
			if p["liveMode"] != "cdn" {
				t.Error("wrong mode")
			}
			return okImou(map[string]any{})
		}
		return nil
	})
	u, err := c.HLS(context.Background(), "d", "0", 0)
	if err != nil || !strings.HasPrefix(u, "https:") || binds != 1 {
		t.Fatal("HLS failed", err)
	}
}
func TestImouTokenExpiryAndRedaction(t *testing.T) {
	calls := 0
	now := time.Now()
	c := mockImou(t, func(m string, p map[string]any) any {
		if m == "accessToken" {
			calls++
			return okImou(map[string]any{"accessToken": "sensitive-token", "expireTime": 120})
		}
		return map[string]any{"result": map[string]any{"code": "DV1007", "msg": "sensitive-token https://private.invalid/?secret=1"}}
	})
	c.now = func() time.Time { return now }
	for i := 0; i < 2; i++ {
		_, err := c.Devices(context.Background())
		if err == nil || strings.Contains(err.Error(), "sensitive") || strings.Contains(err.Error(), "private") {
			t.Fatal("error leaked response")
		}
	}
	if calls != 1 {
		t.Fatal("token not cached")
	}
	now = now.Add(61 * time.Second)
	c.Devices(context.Background())
	if calls != 2 {
		t.Fatal("token did not renew")
	}
	c.baseURL = "https://evil.invalid/openapi"
	if err := c.raw(context.Background(), "x", nil, nil); err == nil {
		t.Fatal("foreign origin accepted")
	}
}
func TestImouRejectRedirect(t *testing.T) {
	targetCalls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetCalls++ }))
	defer target.Close()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 307) }))
	defer s.Close()
	c, _ := NewImouClient("a", "b")
	c.baseURL = s.URL
	c.http = s.Client()
	_, err := c.Devices(context.Background())
	if err == nil || targetCalls != 0 {
		t.Fatal("redirect followed")
	}
}

func TestImouOfficialSigningVector(t *testing.T) {
	got := imouSign("test123456789test123456789", 1706511734, "f5a1ae2d-c09c-4d39-a744-83a5c2c653c2")
	if got != "xjhCQBoJ9hRDsCjyDcHjtDNzRZ3ZJezcawsfWeiaoxU=" {
		t.Fatal("official signature vector mismatch")
	}
}
