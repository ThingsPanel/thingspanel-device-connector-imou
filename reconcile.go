package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	sdk "github.com/thingspanel/device-connector-sdk-go"
)

func startReconciliation(ctx context.Context, platform *sdk.PlatformClient, h *handler) {
	if h.info.BackendURL == "" {
		slog.Warn("binding reconciliation disabled: THINGSPANEL_BACKEND_URL is empty")
		return
	}
	interval := 60 * time.Second
	if raw := strings.TrimSpace(getenv("SERVICE_SYNC_INTERVAL")); raw != "" {
		if d, e := time.ParseDuration(raw); e == nil && d >= 5*time.Second {
			interval = d
		}
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := reconcileOnce(ctx, platform, h); err != nil {
			if sdk.IsAuthFailure(err) {
				slog.Error("reconciliation stopped: managed runtime identity rejected", "error", err)
				return
			}
			slog.Warn("binding reconciliation failed; existing bindings retained")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-h.reconcile:
		}
	}
}

func reconcileOnce(ctx context.Context, platform *sdk.PlatformClient, h *handler) error {
	raw, err := platform.ServiceAccessList(ctx)
	if err != nil {
		return err
	}
	var accesses []map[string]any
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == "null" {
		return fmt.Errorf("incomplete access snapshot")
	}
	if len(raw) > 0 {
		if err = json.Unmarshal(raw, &accesses); err != nil {
			return err
		}
	}
	// Validate the full snapshot before changing any active binding.
	desired := map[string]sdk.DeviceAddRequest{}
	for _, access := range accesses {
		voucher, err := strictMap(access["voucher"])
		if err != nil {
			return err
		}
		rawDevices, exists := access["devices"]
		if !exists {
			return fmt.Errorf("access snapshot is missing devices")
		}
		devices, ok := rawDevices.([]any)
		if !ok {
			if rawDevices == nil {
				devices = []any{}
			} else {
				return fmt.Errorf("invalid access devices")
			}
		}
		for _, item := range devices {
			dev, ok := item.(map[string]any)
			if !ok {
				return fmt.Errorf("invalid device snapshot")
			}
			id, _ := dev["id"].(string)
			if id == "" {
				return fmt.Errorf("snapshot device id is required")
			}
			if _, exists := desired[id]; exists {
				return fmt.Errorf("duplicate snapshot device")
			}
			protocol, err := strictMap(dev["protocol_config"])
			if err != nil {
				return err
			}
			// Device protocol fields may not override the access point's account or credentials.
			for _, key := range []string{"app_id", "app_secret", "alarm_enabled", "message_group"} {
				if _, exists := protocol[key]; exists {
					return fmt.Errorf("account fields are not permitted in device protocol config")
				}
			}
			cfg := clone(voucher)
			for k, v := range protocol {
				cfg[k] = v
			}
			if n, _ := dev["device_number"].(string); n != "" {
				cfg["device_number"] = n
			}
			if err = validateBinding(cfg); err != nil {
				return err
			}
			dv, err := strictMap(dev["voucher"])
			if err != nil {
				return err
			}
			token, _ := dv["username"].(string)
			desired[id] = sdk.DeviceAddRequest{DeviceID: id, DeviceConfig: cfg, AccessToken: token}
		}
	}
	cohort := map[string]map[string]any{}
	for id, r := range desired {
		cohort[id] = r.DeviceConfig
	}
	if err := validateCohort(cohort); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, req := range desired {
		if h.tokens[id] != req.AccessToken || !sameConfig(h.bound[id], req.DeviceConfig) {
			h.disconnectLocked(id)
		}
		h.bound[id] = clone(req.DeviceConfig)
		h.tokens[id] = req.AccessToken
	}
	for id := range h.bound {
		if _, ok := desired[id]; !ok {
			delete(h.bound, id)
			delete(h.tokens, id)
			h.disconnectLocked(id)
		}
	}
	return nil
}

func strictMap(v any) (map[string]any, error) {
	var out map[string]any
	switch x := v.(type) {
	case string:
		if json.Unmarshal([]byte(x), &out) != nil || out == nil {
			return nil, fmt.Errorf("invalid snapshot config")
		}
	case map[string]any:
		out = clone(x)
	default:
		return nil, fmt.Errorf("missing snapshot config")
	}
	return out, nil
}

func parseMap(v any) map[string]any {
	out := map[string]any{}
	switch x := v.(type) {
	case string:
		_ = json.Unmarshal([]byte(x), &out)
	case map[string]any:
		for k, v := range x {
			out[k] = v
		}
	}
	return out
}
func sameConfig(a, b map[string]any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
func getenv(k string) string { return strings.TrimSpace(os.Getenv(k)) }
