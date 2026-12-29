package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type ImouDevice struct {
	DeviceID      string        `json:"deviceId"`
	Name          string        `json:"name"`
	DeviceModel   string        `json:"deviceModel"`
	DeviceCatalog string        `json:"deviceCatalog"`
	Status        int           `json:"status"`
	Channels      []ImouChannel `json:"channels"`
}
type ImouChannel struct {
	ChannelID     int    `json:"channelId"`
	ChannelName   string `json:"channelName"`
	ChannelOnline bool   `json:"channelOnline"`
}
type ImouMessage struct {
	MsgID   string          `json:"msgId"`
	MsgType string          `json:"msgType"`
	MsgBody json.RawMessage `json:"msgBody"`
}
type ImouPullBatch struct {
	Messages    []ImouMessage `json:"messages"`
	Count       int           `json:"count"`
	HasMore     bool          `json:"hasMore"`
	OffsetReset bool          `json:"offsetReset"`
}
type ImouAPIError struct{ Method, Code string }

func (e *ImouAPIError) Error() string {
	return "imou " + e.Method + " rejected request (" + e.Code + ")"
}

type ImouClient struct {
	appID, appSecret, baseURL string
	http                      *http.Client
	mu                        sync.Mutex
	token                     string
	expires                   time.Time
	now                       func() time.Time
}

func NewImouClient(appID, appSecret string) (*ImouClient, error) {
	if strings.TrimSpace(appID) == "" || strings.TrimSpace(appSecret) == "" {
		return nil, errors.New("app_id and app_secret are required")
	}
	return &ImouClient{appID: appID, appSecret: appSecret, baseURL: "https://openapi.lechange.cn/openapi", http: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, now: time.Now}, nil
}
func imouSign(secret string, timestamp int64, nonce string) string {
	key := sha256.Sum256([]byte(secret))
	mac := hmac.New(sha256.New, []byte(hex.EncodeToString(key[:])))
	fmt.Fprintf(mac, "time:%d,nonce:%s,appSecret:%s", timestamp, nonce, secret)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
func imouNonce() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", errors.New("cannot generate request nonce")
	}
	return hex.EncodeToString(b), nil
}
func (c *ImouClient) raw(ctx context.Context, method string, params map[string]any, out any) error {
	// A test server is injected only through package-private fields. Public construction fixes the official origin.
	u, err := url.Parse(c.baseURL)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Host != "openapi.lechange.cn" && u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost" && u.Hostname() != "::1") || (u.Host == "openapi.lechange.cn" && u.Scheme != "https") {
		return errors.New("imou endpoint is not allowed")
	}
	nonce, err := imouNonce()
	if err != nil {
		return err
	}
	ts := c.now().Unix()
	body, err := json.Marshal(map[string]any{"id": nonce, "system": map[string]any{"ver": "1.0", "appId": c.appID, "time": ts, "nonce": nonce, "sign": imouSign(c.appSecret, ts, nonce)}, "params": params})
	if err != nil {
		return errors.New("cannot encode imou request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/"+method, bytes.NewReader(body))
	if err != nil {
		return errors.New("cannot create imou request")
	}
	req.Header.Set("Content-Type", "application/json")
	// Copy the injected client to prohibit redirects even when the caller supplies a custom transport.
	hc := *c.http
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := hc.Do(req)
	if err != nil {
		return errors.New("imou transport failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("imou %s HTTP %d", method, resp.StatusCode)
	}
	var env struct {
		Result struct {
			Code json.RawMessage `json:"code"`
			Data json.RawMessage `json:"data"`
		} `json:"result"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&env); err != nil {
		return errors.New("invalid imou response")
	}
	code := strings.Trim(string(env.Result.Code), "\"")
	if code != "0" {
		if !validImouCode(code) {
			code = "invalid_code"
		}
		return &ImouAPIError{Method: method, Code: code}
	}
	if out != nil {
		if json.Unmarshal(env.Result.Data, out) != nil {
			return errors.New("invalid imou result data")
		}
	}
	return nil
}
func (c *ImouClient) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && c.now().Before(c.expires) {
		return c.token, nil
	}
	var out struct {
		AccessToken string `json:"accessToken"`
		ExpireTime  int64  `json:"expireTime"`
	}
	if err := c.raw(ctx, "accessToken", map[string]any{}, &out); err != nil {
		return "", err
	}
	if out.AccessToken == "" || out.ExpireTime <= 0 {
		return "", errors.New("invalid imou token lifetime")
	}
	ttl := time.Duration(out.ExpireTime) * time.Second
	if ttl > time.Minute {
		ttl -= time.Minute
	}
	c.token = out.AccessToken
	c.expires = c.now().Add(ttl)
	return c.token, nil
}
func (c *ImouClient) call(ctx context.Context, method string, p map[string]any, out any) error {
	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.accessToken(ctx)
		if err != nil {
			return err
		}
		q := make(map[string]any, len(p)+1)
		for k, v := range p {
			q[k] = v
		}
		q["token"] = token
		err = c.raw(ctx, method, q, out)
		var api *ImouAPIError
		if attempt == 0 && errors.As(err, &api) && api.Code == "TK1002" {
			c.mu.Lock()
			if c.token == token {
				c.token = ""
			}
			c.mu.Unlock()
			continue
		}
		return err
	}
	return errors.New("imou authentication failed")
}
func (c *ImouClient) Devices(ctx context.Context) ([]ImouDevice, error) {
	var all []ImouDevice
	seen := map[string]bool{}
	for start := 1; start <= 100001; start += 100 {
		var page struct {
			Devices []ImouDevice `json:"devices"`
		}
		if err := c.call(ctx, "deviceList", map[string]any{"queryRange": fmt.Sprintf("%d-%d", start, start+99)}, &page); err != nil {
			return nil, err
		}
		for _, d := range page.Devices {
			if d.DeviceID == "" || seen[d.DeviceID] {
				return nil, errors.New("invalid or repeating imou device page")
			}
			seen[d.DeviceID] = true
			all = append(all, d)
		}
		if len(page.Devices) < 100 {
			return all, nil
		}
	}
	return nil, errors.New("imou discovery page limit reached")
}
func (c *ImouClient) HLS(ctx context.Context, deviceID, channelID string, streamID int) (string, error) {
	if deviceID == "" || channelID == "" || (streamID != 0 && streamID != 1) {
		return "", errors.New("device, channel and stream (0 or 1) are required")
	}
	p := map[string]any{"deviceId": deviceID, "channelId": channelID}
	var out struct {
		Streams []struct {
			HLS      string `json:"hls"`
			StreamID int    `json:"streamId"`
			Status   string `json:"status"`
		} `json:"streams"`
	}
	err := c.call(ctx, "getLiveStreamInfo", p, &out)
	var api *ImouAPIError
	if errors.As(err, &api) && (api.Code == "LV1002" || api.Code == "LV1005") {
		bind := map[string]any{"deviceId": deviceID, "channelId": channelID, "streamId": streamID, "liveMode": "cdn"}
		err = c.call(ctx, "bindDeviceLive", bind, nil)
		if err != nil && !(errors.As(err, &api) && api.Code == "LV1001") {
			return "", err
		}
		err = c.call(ctx, "getLiveStreamInfo", p, &out)
	}
	if err != nil {
		return "", err
	}
	for _, s := range out.Streams {
		u, e := url.Parse(s.HLS)
		if s.StreamID == streamID && s.Status == "1" && e == nil && u.Scheme == "https" && u.Host != "" && u.User == nil {
			return s.HLS, nil
		}
	}
	return "", errors.New("no active HTTPS HLS stream available")
}
func validImouGroup(group string) bool {
	return group == "group1" || group == "group2" || group == "group3"
}
func (c *ImouClient) PullMessages(ctx context.Context, group string, limit int) (ImouPullBatch, error) {
	var out ImouPullBatch
	if !validImouGroup(group) || limit < 1 || limit > 500 {
		return out, errors.New("group1/group2/group3 and limit 1..500 required")
	}
	err := c.call(ctx, "pullMessages", map[string]any{"group": group, "limit": limit, "autoCommit": false}, &out)
	return out, err
}
func (c *ImouClient) CommitOffset(ctx context.Context, group string) error {
	if !validImouGroup(group) {
		return errors.New("group1/group2/group3 required")
	}
	return c.call(ctx, "commitOffset", map[string]any{"group": group}, nil)
}

func validImouCode(code string) bool {
	if len(code) < 2 || len(code) > 12 {
		return false
	}
	for _, r := range code {
		if !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
