package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type cloudAPI interface {
	Devices(context.Context) ([]ImouDevice, error)
	HLS(context.Context, string, string, int) (string, error)
}
type handler struct {
	info      sdk.ConnectorInfo
	mu        sync.RWMutex
	bound     map[string]map[string]any
	tokens    map[string]string
	clients   map[string]mqtt.Client
	apis      map[string]cloudAPI
	factory   func(string, string) (cloudAPI, error)
	reconcile chan struct{}
}

func newHandler(info sdk.ConnectorInfo) *handler {
	return &handler{info: info, bound: map[string]map[string]any{}, tokens: map[string]string{}, clients: map[string]mqtt.Client{}, apis: map[string]cloudAPI{}, reconcile: make(chan struct{}, 1), factory: func(a, s string) (cloudAPI, error) { return NewImouClient(a, s) }}
}
func (h *handler) FormConfig(context.Context) (sdk.FormConfig, error) {
	return sdk.FormConfig{Schema: map[string]any{"type": "object", "title": "乐橙云接入", "properties": map[string]any{
		"app_id":         map[string]any{"type": "string", "title": "App ID"},
		"app_secret":     map[string]any{"type": "string", "title": "App Secret", "inputType": "password"},
		"stream_quality": map[string]any{"type": "integer", "title": "码流", "enum": []int{0, 1}, "default": 1, "description": "0 主码流，1 辅码流；H.264 视频、AAC 音频"},
		"alarm_enabled":  map[string]any{"type": "boolean", "title": "接收消息通道告警", "default": false, "description": "须先申请消息通道权限，使用专用应用与消费组；未知或未绑定消息会暂停整批确认"},
		"message_group":  map[string]any{"type": "string", "title": "消费组", "enum": []string{"group1", "group2", "group3"}, "default": "group1"},
	}, "required": []string{"app_id", "app_secret"}, "x-order": []string{"app_id", "app_secret", "stream_quality", "alarm_enabled", "message_group"}}}, nil
}
func (h *handler) FormConfigFor(ctx context.Context, r sdk.FormConfigRequest) (sdk.FormConfig, error) {
	if r.FormType == "CFG" {
		return sdk.FormConfig{Schema: map[string]any{"type": "object", "title": "乐橙设备通道", "properties": map[string]any{}}}, nil
	}
	return h.FormConfig(ctx)
}
func (h *handler) RawFormDataFor(_ context.Context, r sdk.FormConfigRequest) (any, bool, error) {
	if r.FormType == "VCRT" {
		return map[string]any{}, true, nil
	}
	return nil, false, nil
}
func (h *handler) api(cfg map[string]any) (cloudAPI, error) {
	a, s := value(cfg, "app_id"), value(cfg, "app_secret")
	if a == "" || s == "" {
		return nil, errors.New("app_id and app_secret are required")
	}
	key := accountKey(cfg)
	h.mu.Lock()
	defer h.mu.Unlock()
	if c := h.apis[key]; c != nil {
		return c, nil
	}
	c, e := h.factory(a, s)
	if e == nil {
		h.apis[key] = c
	}
	return c, e
}
func accountKey(cfg map[string]any) string {
	s := sha256.Sum256([]byte(value(cfg, "app_id") + "\x00" + value(cfg, "app_secret")))
	return hex.EncodeToString(s[:])
}
func (h *handler) ListDevices(ctx context.Context, r sdk.DeviceListRequest) (sdk.DeviceListResponse, error) {
	var cfg map[string]any
	if json.Unmarshal([]byte(r.Voucher), &cfg) != nil {
		return sdk.DeviceListResponse{}, errors.New("invalid access point voucher")
	}
	c, e := h.api(cfg)
	if e != nil {
		return sdk.DeviceListResponse{}, e
	}
	items, e := c.Devices(ctx)
	if e != nil {
		return sdk.DeviceListResponse{}, e
	}
	list := []sdk.DiscoveredDevice{}
	for _, d := range items {
		if d.DeviceID == "" {
			continue
		}
		for _, ch := range d.Channels {
			name := d.Name
			if ch.ChannelName != "" {
				name += " - " + ch.ChannelName
			}
			if name == "" {
				name = "乐橙设备"
			}
			list = append(list, sdk.DiscoveredDevice{DeviceName: name, DeviceNumber: deviceNumber(value(cfg, "app_id") + "\x00" + d.DeviceID + "/" + strconv.Itoa(ch.ChannelID)), Description: "乐橙云设备通道", ProtocolConfig: marshal(map[string]any{"device_serial": d.DeviceID, "channel_no": ch.ChannelID, "device_type": d.DeviceModel}), AdditionalInfo: marshal(map[string]any{"source": "imou", "is_online": ch.ChannelOnline, "observed_at": time.Now().UTC().Format(time.RFC3339)})})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].DeviceNumber < list[j].DeviceNumber })
	page, size := r.Page, r.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 500 {
		size = 500
	}
	if page > len(list)/size+1 {
		return sdk.DeviceListResponse{Total: len(list), List: []sdk.DiscoveredDevice{}}, nil
	}
	start := (page - 1) * size
	if start > len(list) {
		start = len(list)
	}
	end := start + size
	if end > len(list) {
		end = len(list)
	}
	return sdk.DeviceListResponse{Total: len(list), List: list[start:end]}, nil
}
func validateBinding(cfg map[string]any) error {
	if value(cfg, "app_id") == "" || value(cfg, "app_secret") == "" || value(cfg, "device_serial") == "" {
		return errors.New("incomplete imou binding")
	}
	if _, e := channelNumber(cfg); e != nil {
		return e
	}
	if boolValue(cfg, "alarm_enabled") {
		g := value(cfg, "message_group")
		if g != "" && g != "group1" && g != "group2" && g != "group3" {
			return errors.New("invalid message_group")
		}
	}
	return nil
}
func (h *handler) OnDeviceAdd(_ context.Context, r sdk.DeviceAddRequest) error {
	if r.DeviceID == "" {
		return errors.New("device_id is required")
	}
	if e := validateBinding(r.DeviceConfig); e != nil {
		return e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := validateCohortWith(h.bound, r.DeviceID, r.DeviceConfig); err != nil {
		return err
	}
	if h.tokens[r.DeviceID] != r.AccessToken {
		h.disconnectLocked(r.DeviceID)
	}
	h.bound[r.DeviceID] = clone(r.DeviceConfig)
	h.tokens[r.DeviceID] = r.AccessToken
	return nil
}
func (h *handler) OnConfigUpdate(_ context.Context, r sdk.ConfigUpdateRequest) error {
	if e := validateBinding(r.DeviceConfig); e != nil {
		return e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := validateCohortWith(h.bound, r.DeviceID, r.DeviceConfig); err != nil {
		return err
	}
	if _, ok := h.bound[r.DeviceID]; !ok {
		return errors.New("device is not bound")
	}
	h.disconnectLocked(r.DeviceID)
	h.bound[r.DeviceID] = clone(r.DeviceConfig)
	return nil
}
func (h *handler) disconnectLocked(id string) {
	if c := h.clients[id]; c != nil {
		c.Disconnect(100)
	}
	delete(h.clients, id)
}
func (h *handler) OnDeviceDelete(_ context.Context, r sdk.DeviceDeleteRequest) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.bound, r.DeviceID)
	delete(h.tokens, r.DeviceID)
	h.disconnectLocked(r.DeviceID)
	return nil
}
func (h *handler) OnEvent(context.Context, sdk.EventNotification) error {
	select {
	case h.reconcile <- struct{}{}:
	default:
	}
	return nil
}

// Play URLs are returned only to the immediate caller, never to telemetry or local state.
func (h *handler) OnCommand(ctx context.Context, r sdk.CommandRequest) (sdk.CommandResponse, error) {
	h.mu.RLock()
	cfg := clone(h.bound[r.DeviceID])
	h.mu.RUnlock()
	if len(cfg) == 0 {
		return sdk.CommandResponse{}, errors.New("device is not bound")
	}
	method := value(r.Command, "method")
	p := r.Command["params"]
	if method == "" && len(r.Command) == 1 {
		if v, ok := r.Command["query"]; ok {
			method = "query"
			p = v
		}
	}
	if method != "query" {
		return sdk.CommandResponse{}, errors.New("only query is supported")
	}
	key, _ := p.(string)
	if m, ok := p.(map[string]any); ok {
		key = value(m, "key")
	}
	if key == "" {
		key = "stream_url"
	}
	ch, e := channelNumber(cfg)
	if e != nil {
		return sdk.CommandResponse{}, e
	}
	if key == "state" {
		return sdk.CommandResponse{OK: true, Message: marshal(map[string]any{"source": "imou", "imou_device_serial": value(cfg, "device_serial"), "imou_channel_no": ch})}, nil
	}
	if key != "stream_url" {
		return sdk.CommandResponse{}, errors.New("unsupported query")
	}
	c, e := h.api(cfg)
	if e != nil {
		return sdk.CommandResponse{}, e
	}
	q := 1
	if raw, ok := cfg["stream_quality"]; ok {
		n, err := strconv.Atoi(fmt.Sprint(raw))
		if err != nil || (n != 0 && n != 1) {
			return sdk.CommandResponse{}, errors.New("stream_quality must be 0 or 1")
		}
		q = n
	}
	address, e := c.HLS(ctx, value(cfg, "device_serial"), strconv.Itoa(ch), q)
	if e != nil {
		return sdk.CommandResponse{}, e
	}
	h.mu.RLock()
	same := sameConfig(h.bound[r.DeviceID], cfg)
	h.mu.RUnlock()
	if !same {
		return sdk.CommandResponse{}, errors.New("binding changed during query")
	}
	return sdk.CommandResponse{OK: true, Message: marshal(map[string]any{"imou_play_url_hls": address, "imou_stream_expire_at": "", "imou_device_serial": value(cfg, "device_serial"), "imou_channel_no": ch, "source": "imou"})}, nil
}
func channelNumber(cfg map[string]any) (int, error) {
	v, ok := cfg["channel_no"]
	if !ok {
		return 0, errors.New("channel_no is required")
	}
	n, e := strconv.Atoi(fmt.Sprint(v))
	if e != nil || n < 0 {
		return 0, errors.New("invalid channel_no")
	}
	return n, nil
}
func value(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	v, ok := m[k]
	if !ok || v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}
func boolValue(m map[string]any, k string) bool { v, _ := strconv.ParseBool(value(m, k)); return v }
func marshal(v any) string                      { b, _ := json.Marshal(v); return string(b) }
func clone(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	return out
}
func deviceNumber(id string) string {
	s := sha256.Sum256([]byte(id))
	return "imou-" + hex.EncodeToString(s[:15])
}
func (h *handler) snapshot() (map[string]map[string]any, map[string]string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	cfg := map[string]map[string]any{}
	tok := map[string]string{}
	for id, c := range h.bound {
		cfg[id] = clone(c)
		tok[id] = h.tokens[id]
	}
	return cfg, tok
}
func (h *handler) mqttClient(id, token string) mqtt.Client {
	h.mu.Lock()
	defer h.mu.Unlock()
	if token == "" || h.tokens[id] != token || h.info.MQTTBroker == "" {
		return nil
	}
	if c := h.clients[id]; c != nil && c.IsConnected() {
		return c
	}
	h.disconnectLocked(id)
	opts := mqtt.NewClientOptions().AddBroker(h.info.MQTTBroker).SetClientID("imou-" + id).SetUsername(token).SetConnectTimeout(5 * time.Second).SetAutoReconnect(false)
	c := mqtt.NewClient(opts)
	t := c.Connect()
	if !t.WaitTimeout(6*time.Second) || t.Error() != nil {
		c.Disconnect(0)
		return nil
	}
	h.clients[id] = c
	return c
}
func (h *handler) close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id := range h.clients {
		h.disconnectLocked(id)
	}
}

// A cloud app/group is a shared offset, so conflicting credentials or groups
// must be changed in one complete platform snapshot rather than double-consumed.
func validateCohortWith(current map[string]map[string]any, id string, cfg map[string]any) error {
	proposed := map[string]map[string]any{}
	for k, v := range current {
		proposed[k] = v
	}
	proposed[id] = cfg
	return validateCohort(proposed)
}
func validateCohort(configs map[string]map[string]any) error {
	accounts := map[string]string{}
	groups := map[string]string{}
	for _, cfg := range configs {
		a := value(cfg, "app_id")
		key := accountKey(cfg)
		if prior, ok := accounts[a]; ok && prior != key {
			return errors.New("conflicting credentials for cloud app; reconcile all bindings together")
		}
		accounts[a] = key
		if boolValue(cfg, "alarm_enabled") {
			g := value(cfg, "message_group")
			if g == "" {
				g = "group1"
			}
			if prior, ok := groups[a]; ok && prior != g {
				return errors.New("one message group per cloud app is required")
			}
			groups[a] = g
		}
	}
	return nil
}
