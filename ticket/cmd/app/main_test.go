package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRunRejectsInvalidConfig(t *testing.T) {
	t.Setenv("CONFIG_PATH", "../../config.yaml")
	t.Setenv("LISTEN_ADDR", "invalid")
	if err := run(t.Context()); err == nil || !strings.Contains(err.Error(), "LISTEN_ADDR") {
		t.Fatalf("expected invalid listen address, got %v", err)
	}
}

func TestRunStopsBeforeServingWhenDatabaseInitFails(t *testing.T) {
	t.Setenv("CONFIG_PATH", "../../config.docker.yaml")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancelled storage initialization, got %v", err)
	}
}
