package main

import (
	"context"
	"log/slog"
	"testing"
)

func TestNewLogger_ValidLevel(t *testing.T) {
	logger := newLogger("debug")
	if !logger.Handler().Enabled(context.Background(), slog.LevelDebug) {
		t.Error("expected debug level to be enabled")
	}
}

func TestNewLogger_InvalidLevelFallsBackToInfo(t *testing.T) {
	logger := newLogger("not-a-real-level")
	if logger.Handler().Enabled(context.Background(), slog.LevelDebug) {
		t.Error("debug should not be enabled when falling back to info")
	}
	if !logger.Handler().Enabled(context.Background(), slog.LevelInfo) {
		t.Error("info should be enabled by default")
	}
}
