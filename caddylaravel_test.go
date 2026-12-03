package caddylaravel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

func TestCaddyModule(t *testing.T) {
	module := (Laravel{}).CaddyModule()
	if module.ID != "http.handlers.laravel" {
		t.Fatalf("module ID = %q, want %q", module.ID, "http.handlers.laravel")
	}
	if _, ok := module.New().(*Laravel); !ok {
		t.Fatalf("module constructor returned %T, want *Laravel", module.New())
	}
}

func TestParseLaravel(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "no arguments", input: "laravel\n"},
		{name: "rejects arguments", input: "laravel extra\n", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := httpcaddyfile.Helper{Dispenser: caddyfile.NewTestDispenser(tt.input)}
			handler, err := parseLaravel(h)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseLaravel() error = %v, wantErr %t", err, tt.wantErr)
			}
			if err == nil {
				if _, ok := handler.(*Laravel); !ok {
					t.Fatalf("parseLaravel() returned %T, want *Laravel", handler)
				}
			}
		})
	}
}

func TestProvisionServeHTTPCleanup(t *testing.T) {
	originalFactory := optionsFactory
	t.Cleanup(func() { optionsFactory = originalFactory })
	SetOptionsFactory(func() laravel.Options {
		return laravel.Options{
			Env: config.NewEnv(map[string]string{
				"APP_KEY": "base64:MTIzNDU2Nzg5MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTI=",
			}),
			Routes: laravel.Routes{Health: "/health"},
		}
	})

	ctx, cancel := caddy.NewContext(caddy.Context{Context: context.Background()})
	defer cancel()

	handler := &Laravel{}
	if err := handler.Provision(ctx); err != nil {
		t.Fatalf("Provision() error = %v", err)
	}

	recorder := httptest.NewRecorder()
	handlerErr := handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil), nil)
	if handlerErr != nil {
		t.Fatalf("ServeHTTP() error = %v", handlerErr)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("health route status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	if err := handler.Cleanup(); err != nil {
		t.Fatalf("Cleanup() error = %v", err)
	}
}

func TestProvisionWrapsLaravelError(t *testing.T) {
	originalFactory := optionsFactory
	t.Cleanup(func() { optionsFactory = originalFactory })
	SetOptionsFactory(func() laravel.Options {
		return laravel.Options{Env: config.NewEnv(map[string]string{"APP_DEBUG": "not-a-bool"})}
	})

	ctx, cancel := caddy.NewContext(caddy.Context{Context: context.Background()})
	defer cancel()

	err := (&Laravel{}).Provision(ctx)
	if err == nil || !strings.Contains(err.Error(), "unable to provision handler:") {
		t.Fatalf("Provision() error = %v, want wrapped Laravel configuration error", err)
	}
}

func TestCleanupWithoutApp(t *testing.T) {
	if err := (&Laravel{}).Cleanup(); err != nil {
		t.Fatalf("Cleanup() error = %v, want nil", err)
	}
}
