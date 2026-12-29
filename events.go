package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"
)

const maxEventDedupEntries = 100000
const maxEventDedupBytes = 8 << 20

type EventClient interface {
	PullMessages(context.Context, string, int) (ImouPullBatch, error)
	CommitOffset(context.Context, string) error
}
type ImouEvent struct {
	MsgID, AppID, DeviceID, ChannelID, AlarmID, AlarmName string
	AlarmTime                                             time.Time
}

func (e ImouEvent) Telemetry() map[string]any {
	channelNo, _ := strconv.Atoi(e.ChannelID) // parseImouEvent validates the decimal channel.
	return map[string]any{"imou_alarm": true, "imou_alarm_id": e.AlarmID, "imou_alarm_name": e.AlarmName, "imou_alarm_time": e.AlarmTime.UTC().Format(time.RFC3339), "imou_device_serial": e.DeviceID, "imou_channel_no": channelNo, "imou_observed_at": time.Now().UTC().Format(time.RFC3339)}
}

type EventConsumerConfig struct {
	AppID, Group, StateDir string
	Client                 EventClient
	Bound                  func(ImouEvent) bool
	Deliver                func(context.Context, ImouEvent) error
}
type EventConsumerStatus struct {
	OffsetReset           bool
	Delivered, Duplicates uint64
	LastError             string
}
type EventConsumer struct {
	mu      sync.Mutex
	cfg     EventConsumerConfig
	lock    *os.File
	path    string
	seen    map[string]bool
	status  EventConsumerStatus
	pending *ImouPullBatch
}

func NewEventConsumer(c EventConsumerConfig) (*EventConsumer, error) {
	if c.AppID == "" || c.StateDir == "" || c.Client == nil || c.Bound == nil || c.Deliver == nil {
		return nil, errors.New("event consumer requires app, persistent state directory, client, binding and delivery callbacks")
	}
	if c.Group != "group1" && c.Group != "group2" && c.Group != "group3" {
		return nil, errors.New("invalid event group")
	}
	if err := os.MkdirAll(c.StateDir, 0700); err != nil {
		return nil, err
	}
	h := sha256.Sum256([]byte(c.AppID + "\x00" + c.Group))
	base := filepath.Join(c.StateDir, hex.EncodeToString(h[:]))
	f, err := os.OpenFile(base+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("event app/group already has a consumer in this state volume")
	}
	e := &EventConsumer{cfg: c, lock: f, path: base + ".json", seen: map[string]bool{}}
	stateFile, err := os.Open(e.path)
	var raw []byte
	if err == nil {
		raw, err = io.ReadAll(io.LimitReader(stateFile, maxEventDedupBytes+1))
		stateFile.Close()
		if len(raw) > maxEventDedupBytes {
			err = errors.New("dedup state size limit exceeded")
		}
	}
	if err == nil {
		err = json.Unmarshal(raw, &e.seen)
		if err == nil && e.seen == nil {
			err = errors.New("empty dedup state")
		}
	}
	if err != nil && !os.IsNotExist(err) {
		e.Close()
		return nil, fmt.Errorf("load event dedup state: %w", err)
	}
	if len(e.seen) > maxEventDedupEntries {
		e.Close()
		return nil, errors.New("dedup state entry limit exceeded")
	}
	for key, done := range e.seen {
		decoded, er := hex.DecodeString(key)
		if er != nil || len(decoded) != sha256.Size || !done {
			e.Close()
			return nil, errors.New("invalid dedup state entry")
		}
	}
	return e, nil
}
func (e *EventConsumer) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.lock == nil {
		return nil
	}
	err := e.lock.Close()
	e.lock = nil
	return err
}
func (e *EventConsumer) Status() EventConsumerStatus {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.status
}
func (e *EventConsumer) save() error {
	raw, err := json.Marshal(e.seen)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(e.path), ".dedup-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(raw)
	}
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		return err
	}
	if err = os.Rename(tmp, e.path); err != nil {
		return err
	}
	d, err := os.Open(filepath.Dir(e.path))
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
func (e *EventConsumer) PollOnce(ctx context.Context) (err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.status.LastError = err.Error()
		} else {
			e.status.LastError = ""
		}
	}()
	if e.lock == nil {
		return errors.New("event consumer closed")
	}
	if e.pending == nil {
		b, pullErr := e.cfg.Client.PullMessages(ctx, e.cfg.Group, 500)
		if pullErr != nil {
			return pullErr
		}
		e.pending = &b
	}
	b := *e.pending
	if b.OffsetReset {
		e.status.OffsetReset = true
	}
	if b.Count != len(b.Messages) || b.Count < 0 || b.Count > 500 {
		return errors.New("inconsistent event batch count; batch not committed")
	}
	for _, m := range b.Messages {
		if err = ctx.Err(); err != nil {
			return err
		}
		if m.MsgID == "" {
			return errors.New("event missing msgId; batch not committed")
		}
		h := sha256.Sum256([]byte(m.MsgID))
		key := hex.EncodeToString(h[:])
		event, er := parseImouEvent(m)
		if er != nil {
			return er
		}
		if event.AppID != "" && event.AppID != e.cfg.AppID {
			return errors.New("event application mismatch; batch not committed")
		}
		if !e.cfg.Bound(event) {
			return errors.New("event device/channel is not bound; batch not committed")
		}
		if e.seen[key] {
			e.status.Duplicates++
			continue
		}
		if len(e.seen) >= maxEventDedupEntries {
			return errors.New("dedup state entry limit reached; batch not committed; operator action required")
		}
		if er = e.cfg.Deliver(ctx, event); er != nil {
			return errors.New("platform event delivery failed; batch not committed")
		}
		e.seen[key] = true
		if er = e.save(); er != nil {
			delete(e.seen, key)
			return fmt.Errorf("persist event delivery: %w", er)
		}
		e.status.Delivered++
	}
	if len(b.Messages) > 0 {
		if err = ctx.Err(); err != nil {
			return err
		}
		for _, m := range b.Messages {
			event, er := parseImouEvent(m)
			if er != nil {
				return er
			}
			if event.AppID != "" && event.AppID != e.cfg.AppID {
				return errors.New("event application mismatch; batch not committed")
			}
			if !e.cfg.Bound(event) {
				return errors.New("event binding changed; batch not committed")
			}
		}
		if err = e.cfg.Client.CommitOffset(ctx, e.cfg.Group); err != nil {
			return err
		}
		e.pending = nil
		return nil
	}
	e.pending = nil
	return nil
}
func parseImouEvent(m ImouMessage) (ImouEvent, error) {
	var r map[string]json.RawMessage
	body := bytes.TrimSpace(m.MsgBody)
	if len(body) > 0 && body[0] == '"' {
		var s string
		if err := json.Unmarshal(body, &s); err != nil {
			return ImouEvent{}, errors.New("invalid event body")
		}
		body = []byte(s)
	}
	if json.Unmarshal(body, &r) != nil {
		return ImouEvent{}, errors.New("invalid event body; batch not committed")
	}
	str := func(k string) string {
		var s string
		if json.Unmarshal(r[k], &s) == nil {
			return s
		}
		var n json.Number
		if json.Unmarshal(r[k], &n) == nil {
			return n.String()
		}
		return ""
	}
	e := ImouEvent{MsgID: m.MsgID, AppID: str("appId"), DeviceID: str("did"), ChannelID: str("cid"), AlarmID: str("alarmId"), AlarmName: str("msgType")}
	if e.ChannelID == "" {
		e.ChannelID = str("channelId")
	}
	for _, digit := range e.ChannelID {
		if digit < '0' || digit > '9' {
			return e, errors.New("invalid event channel; batch not committed")
		}
	}
	if n, err := strconv.Atoi(e.ChannelID); err != nil || n < 0 {
		return e, errors.New("invalid event channel; batch not committed")
	}
	if e.AlarmID == "" {
		e.AlarmID = str("id")
	}
	if e.AlarmID == "" {
		e.AlarmID = m.MsgID
	}
	if e.AlarmName == "iotEvent" {
		var c struct {
			Event string `json:"event"`
		}
		if json.Unmarshal(r["content"], &c) != nil || c.Event == "" {
			return e, errors.New("unrecognized IoT event; batch not committed")
		}
		e.AlarmName = c.Event
	}
	known := map[string]bool{"videoMotion": true, "mobileDetect": true, "human": true, "alarmPIR": true, "crossRegionDetection": true, "crossLineDetection": true, "videoBlind": true, "alarmLocal": true, "gasAlarm": true, "smokeAlarm": true, "waterAlarm": true, "fireAlarm": true, "sensorAbnormal": true, "unknownAlarm": true, "32000": true, "33000": true, "312200": true}
	if !known[e.AlarmName] {
		return e, errors.New("unsupported event type; batch not committed; review type mapping")
	}
	// Envelope types are containers. Require a concrete documented alarm type inside the body.
	if e.AlarmName == "" || e.AlarmName == "alarm" || e.DeviceID == "" || e.ChannelID == "" {
		return e, errors.New("unrecognized event identity/type; batch not committed")
	}
	ts := str("utcTime")
	if ts == "" {
		ts = str("time")
	}
	var err error
	if ts == "" {
		return e, errors.New("missing event UTC timestamp; batch not committed")
	}
	if n, er := strconv.ParseInt(ts, 10, 64); er == nil && (len(ts) == 10 || len(ts) == 13) && n > 0 {
		if n > 1e12 {
			e.AlarmTime = time.UnixMilli(n)
		} else {
			e.AlarmTime = time.Unix(n, 0)
		}
	} else {
		e.AlarmTime, err = time.Parse("20060102T150405", ts)
		if err != nil {
			return e, errors.New("invalid event UTC timestamp; batch not committed")
		}
	}
	return e, nil
}
