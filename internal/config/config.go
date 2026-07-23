// Package config loads runtime configuration for the coding agent from
// environment variables, applying production-sane defaults.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime configuration for the agent server.
type Config struct {
	// LogLevel controls slog verbosity: debug, info, warn, or error.
	LogLevel string

	// OllamaHost is the base URL of the Ollama server used as the reasoning engine.
	OllamaHost string

	// OllamaModel is the model tag requested for every chat completion.
	OllamaModel string

	// MaxIterations bounds how many LLM turns a single implement() session may take
	// before it is aborted as incomplete.
	MaxIterations int

	// ToolTimeout bounds how long a single tool execution (e.g. run_terminal) may run.
	ToolTimeout time.Duration

	// MaxToolOutputBytes caps how much output a single tool result may feed back
	// into the conversation, protecting the model's context window.
	MaxToolOutputBytes int

	// TerminalDenylist holds substrings that, if present in a run_terminal or
	// run_tests command, cause the tool to refuse to execute it. Empty by
	// default: this is a local dev tool running on the user's own machine
	// with the same trust model as Aider/Cline, not a hardened sandbox.
	TerminalDenylist []string
}

// defaults returns a Config populated with production-sane defaults.
func defaults() Config {
	return Config{
		LogLevel:           "info",
		OllamaHost:         "http://localhost:11434",
		OllamaModel:        "qwen2.5-coder:32b-instruct",
		MaxIterations:      40,
		ToolTimeout:        5 * time.Minute,
		MaxToolOutputBytes: 200_000,
	}
}

// Load builds a Config from environment variables, falling back to defaults
// for anything unset. It returns an error if a set value fails to parse.
func Load() (Config, error) {
	cfg := defaults()

	if v, ok := os.LookupEnv("AGENT_LOG_LEVEL"); ok {
		cfg.LogLevel = v
	}
	if v, ok := os.LookupEnv("AGENT_OLLAMA_HOST"); ok {
		cfg.OllamaHost = v
	}
	if v, ok := os.LookupEnv("AGENT_OLLAMA_MODEL"); ok {
		cfg.OllamaModel = v
	}

	if v, ok := os.LookupEnv("AGENT_MAX_ITERATIONS"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("config: AGENT_MAX_ITERATIONS must be a positive integer, got %q", v)
		}
		cfg.MaxIterations = n
	}

	if v, ok := os.LookupEnv("AGENT_TOOL_TIMEOUT"); ok {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("config: AGENT_TOOL_TIMEOUT must be a positive duration, got %q", v)
		}
		cfg.ToolTimeout = d
	}

	if v, ok := os.LookupEnv("AGENT_MAX_TOOL_OUTPUT_BYTES"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("config: AGENT_MAX_TOOL_OUTPUT_BYTES must be a positive integer, got %q", v)
		}
		cfg.MaxToolOutputBytes = n
	}

	if v, ok := os.LookupEnv("AGENT_TERMINAL_DENYLIST"); ok {
		cfg.TerminalDenylist = splitNonEmpty(v, ",")
	}

	return cfg, nil
}

// splitNonEmpty splits s on sep, trims whitespace from each part, and drops
// empty parts.
func splitNonEmpty(s, sep string) []string {
	var out []string
	for _, part := range strings.Split(s, sep) {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
