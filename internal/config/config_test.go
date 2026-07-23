package config

import (
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "info")
	}
	if cfg.OllamaModel != "qwen2.5-coder:32b-instruct" {
		t.Errorf("OllamaModel = %q, want default model", cfg.OllamaModel)
	}
	if cfg.MaxIterations != 40 {
		t.Errorf("MaxIterations = %d, want 40", cfg.MaxIterations)
	}
}

func TestLoad_EnvOverrides(t *testing.T) {
	t.Setenv("AGENT_LOG_LEVEL", "debug")
	t.Setenv("AGENT_OLLAMA_HOST", "http://example.internal:1234")
	t.Setenv("AGENT_MAX_ITERATIONS", "10")
	t.Setenv("AGENT_TOOL_TIMEOUT", "30s")
	t.Setenv("AGENT_MAX_TOOL_OUTPUT_BYTES", "1024")
	t.Setenv("AGENT_TERMINAL_DENYLIST", "rm -rf /, sudo ,  ")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}
	if cfg.OllamaHost != "http://example.internal:1234" {
		t.Errorf("OllamaHost = %q, want override", cfg.OllamaHost)
	}
	if cfg.MaxIterations != 10 {
		t.Errorf("MaxIterations = %d, want 10", cfg.MaxIterations)
	}
	if cfg.ToolTimeout != 30*time.Second {
		t.Errorf("ToolTimeout = %v, want 30s", cfg.ToolTimeout)
	}
	if cfg.MaxToolOutputBytes != 1024 {
		t.Errorf("MaxToolOutputBytes = %d, want 1024", cfg.MaxToolOutputBytes)
	}
	wantDenylist := []string{"rm -rf /", "sudo"}
	if len(cfg.TerminalDenylist) != len(wantDenylist) {
		t.Fatalf("TerminalDenylist = %v, want %v", cfg.TerminalDenylist, wantDenylist)
	}
	for i, want := range wantDenylist {
		if cfg.TerminalDenylist[i] != want {
			t.Errorf("TerminalDenylist[%d] = %q, want %q", i, cfg.TerminalDenylist[i], want)
		}
	}
}

func TestLoad_InvalidValues(t *testing.T) {
	tests := []struct {
		name string
		env  string
		val  string
	}{
		{"non-numeric iterations", "AGENT_MAX_ITERATIONS", "abc"},
		{"zero iterations", "AGENT_MAX_ITERATIONS", "0"},
		{"negative iterations", "AGENT_MAX_ITERATIONS", "-5"},
		{"invalid duration", "AGENT_TOOL_TIMEOUT", "not-a-duration"},
		{"zero duration", "AGENT_TOOL_TIMEOUT", "0s"},
		{"non-numeric output bytes", "AGENT_MAX_TOOL_OUTPUT_BYTES", "big"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.env, tt.val)
			if _, err := Load(); err == nil {
				t.Errorf("Load() with %s=%q: want error, got nil", tt.env, tt.val)
			}
		})
	}
}
