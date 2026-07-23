// Command server runs the local coding agent's MCP server process.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"coding-agent/internal/config"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := newLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("coding agent server starting",
		"ollama_host", cfg.OllamaHost,
		"ollama_model", cfg.OllamaModel,
		"max_iterations", cfg.MaxIterations,
	)

	// TODO(phase-5): wire in the MCP server + agent runtime here. For now
	// this skeleton just proves config, logging, and graceful shutdown work.
	<-ctx.Done()

	logger.Info("shutdown signal received, stopping server")
	return nil
}

// newLogger builds a JSON structured logger at the requested level, falling
// back to info if the level string doesn't parse.
func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return slog.New(handler)
}
