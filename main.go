package main

import (
	"context"
	"errors"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Pragma", "no-cache")
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		next.ServeHTTP(w, r)
	})
}
func main() {
	info := sdk.FromEnv()
	if info.ServiceIdentifier != "imou" || info.InstanceID == "" {
		slog.Error("CONNECTOR_SERVICE_IDENTIFIER=imou and CONNECTOR_INSTANCE_ID are required")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	h := newHandler(info)
	server := sdk.NewServer(info, h)
	done := make(chan struct{})
	go func() { defer close(done); h.runTelemetry(ctx) }()
	go startReconciliation(ctx, server.Platform(), h)
	go heartbeat(ctx, server.Platform(), info.HeartbeatInterval)
	addr := info.ListenAddr
	if addr == "" {
		addr = ":9001"
	}
	httpServer := &http.Server{Addr: addr, Handler: noStore(server), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shut)
	}()
	slog.Info("imou connector listening", "addr", addr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("connector listener failed")
		stop()
	}
	stop()
	<-done
}
func heartbeat(ctx context.Context, p *sdk.PlatformClient, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if err := p.Heartbeat(ctx); err != nil {
			if sdk.IsAuthFailure(err) {
				slog.Error("managed runtime heartbeat stopped: identity rejected")
				return
			}
			slog.Warn("managed runtime heartbeat failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
