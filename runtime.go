package main

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"
)

func (h *handler) eventTargets(account string, e ImouEvent) []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := []string{}
	for id, cfg := range h.bound {
		ch, err := channelNumber(cfg)
		if err == nil && accountKey(cfg) == account && value(cfg, "device_serial") == e.DeviceID && strconv.Itoa(ch) == e.ChannelID && boolValue(cfg, "alarm_enabled") {
			ids = append(ids, id)
		}
	}
	return ids
}
func (h *handler) deliverEvent(ctx context.Context, account string, e ImouEvent) error {
	ids := h.eventTargets(account, e)
	if len(ids) == 0 {
		return errors.New("event binding unavailable")
	}
	raw := []byte(marshal(e.Telemetry()))
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		h.mu.RLock()
		cfg := clone(h.bound[id])
		token := h.tokens[id]
		h.mu.RUnlock()
		ch, err := channelNumber(cfg)
		if err != nil || accountKey(cfg) != account || value(cfg, "device_serial") != e.DeviceID || strconv.Itoa(ch) != e.ChannelID {
			return errors.New("event binding changed")
		}
		c := h.mqttClient(id, token)
		if c == nil {
			return errors.New("MQTT connection unavailable")
		}
		t := c.Publish("devices/telemetry", 1, false, raw)
		if !t.WaitTimeout(6*time.Second) || t.Error() != nil {
			return errors.New("MQTT telemetry not acknowledged")
		}
	}
	return nil
}
func (h *handler) runTelemetry(ctx context.Context) {
	consumers := map[string]*EventConsumer{}
	lastErrors := map[string]string{}
	defer func() {
		for _, c := range consumers {
			_ = c.Close()
		}
		h.close()
	}()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		cfgs, _ := h.snapshot()
		wanted := map[string]map[string]any{}
		for _, cfg := range cfgs {
			if !boolValue(cfg, "alarm_enabled") {
				continue
			}
			group := value(cfg, "message_group")
			if group == "" {
				group = "group1"
			}
			wanted[accountKey(cfg)+":"+group] = cfg
		}
		for key, c := range consumers {
			if _, ok := wanted[key]; !ok {
				_ = c.Close()
				delete(consumers, key)
				delete(lastErrors, key)
			}
		}
		for key, cfg := range wanted {
			if ctx.Err() != nil {
				return
			}
			group := value(cfg, "message_group")
			if group == "" {
				group = "group1"
			}
			account := accountKey(cfg)
			c := consumers[key]
			var err error
			if c == nil {
				var api cloudAPI
				api, err = h.api(cfg)
				if err == nil {
					client, ok := api.(EventClient)
					if !ok {
						err = errors.New("message API unavailable")
					} else {
						c, err = NewEventConsumer(EventConsumerConfig{AppID: value(cfg, "app_id"), Group: group, StateDir: getenv("IMOU_STATE_DIR"), Client: client, Bound: func(e ImouEvent) bool { return len(h.eventTargets(account, e)) > 0 }, Deliver: func(ctx context.Context, e ImouEvent) error { return h.deliverEvent(ctx, account, e) }})
						if err == nil {
							consumers[key] = c
						}
					}
				}
			}
			if err == nil {
				err = c.PollOnce(ctx)
				if c.Status().OffsetReset && lastErrors[key] != "offset reset" {
					slog.Warn("imou message offset reset; historical events exceeded cloud retention")
					lastErrors[key] = "offset reset"
				}
			}
			if err != nil {
				if lastErrors[key] != err.Error() {
					slog.Warn("imou alarm consumption paused; check message permission, binding and persistent state", "reason", err.Error())
					lastErrors[key] = err.Error()
				}
			} else if lastErrors[key] != "offset reset" {
				delete(lastErrors, key)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
