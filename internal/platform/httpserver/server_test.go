package httpserver

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/assumeengagetry/distributed-commerce/internal/config"
)

func TestServeCallsShutdownStartedBeforeGracefulShutdown(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var callbackCalls atomic.Int32
	err := Serve(
		ctx,
		config.HTTPConfig{
			Address: "127.0.0.1:0", ReadHeaderTimeout: time.Second,
			ReadTimeout: time.Second, WriteTimeout: time.Second,
			IdleTimeout: time.Second, ShutdownTimeout: time.Second,
		},
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		func() { callbackCalls.Add(1) },
	)
	if err != nil {
		t.Fatalf("Serve() error = %v", err)
	}
	if callbackCalls.Load() != 1 {
		t.Fatalf("shutdown callback calls = %d, want 1", callbackCalls.Load())
	}
}

func TestServeRejectsInvalidConfig(t *testing.T) {
	t.Parallel()

	validConfig := func() config.HTTPConfig {
		return config.HTTPConfig{
			Address: "127.0.0.1:0", ReadHeaderTimeout: time.Second,
			ReadTimeout: time.Second, WriteTimeout: time.Second,
			IdleTimeout: time.Second, ShutdownTimeout: time.Second,
		}
	}
	tests := []struct {
		name   string
		mutate func(*config.HTTPConfig)
	}{
		{name: "missing address", mutate: func(cfg *config.HTTPConfig) { cfg.Address = "" }},
		{name: "missing read header timeout", mutate: func(cfg *config.HTTPConfig) { cfg.ReadHeaderTimeout = 0 }},
		{name: "negative read timeout", mutate: func(cfg *config.HTTPConfig) { cfg.ReadTimeout = -time.Second }},
		{name: "missing write timeout", mutate: func(cfg *config.HTTPConfig) { cfg.WriteTimeout = 0 }},
		{name: "missing idle timeout", mutate: func(cfg *config.HTTPConfig) { cfg.IdleTimeout = 0 }},
		{name: "missing shutdown timeout", mutate: func(cfg *config.HTTPConfig) { cfg.ShutdownTimeout = 0 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			cfg := validConfig()
			test.mutate(&cfg)
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			err := Serve(
				ctx,
				cfg,
				slog.New(slog.NewJSONHandler(io.Discard, nil)),
				http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
				nil,
			)
			if err == nil {
				t.Fatal("Serve() error = nil, want invalid configuration error")
			}
		})
	}
}
