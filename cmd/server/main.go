// Command server runs the local coding agent's MCP server process.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"coding-agent/internal/config"
	"coding-agent/internal/mcp"
	"coding-agent/internal/ollama"
	"coding-agent/internal/runtime"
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

	llmClient := ollama.New(cfg.OllamaHost, cfg.OllamaModel)
	agent := runtime.New(llmClient, cfg, logger)
	server := mcp.NewServer(agent, &sdkmcp.Implementation{Name: "coding-agent", Version: "0.1.0"})

	// Run returns whenever the session ends: the client (Cursor) closing
	// the pipe is the ordinary way that happens, indistinguishable here
	// from a real transport fault, so this always exits 0 once the
	// process has successfully started serving.
	if runErr := server.Run(ctx, &sdkmcp.StdioTransport{}); runErr != nil {
		logger.Warn("mcp session ended", "error", runErr)
	} else {
		logger.Info("mcp session ended cleanly")
	}
	return nil
}

// newLogger builds a JSON structured logger at the requested level, falling
// back to info if the level string doesn't parse. Logs go to stderr, not
// stdout: stdout carries the MCP JSON-RPC stream over the stdio transport,
// and mixing log lines into it would corrupt the protocol.
func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}
	handler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: lvl})
	return slog.New(handler)
}
