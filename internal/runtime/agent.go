// Package runtime is the agent runtime: the product this whole project
// exists to build. It receives an implementation request, runs the
// tool-calling loop against an llm.Client, and returns the outcome. It
// knows nothing about MCP or Cursor - internal/mcp is just a transport
// that calls AgentRuntime.Implement.
package runtime

import (
	"context"
	"fmt"
	"log/slog"

	"coding-agent/internal/config"
	"coding-agent/internal/llm"
)

// AgentRuntime executes implementation tasks against a repository, one
// isolated Session per call.
type AgentRuntime struct {
	llmClient llm.Client
	cfg       config.Config
	log       *slog.Logger
}

// New returns an AgentRuntime backed by the given LLM client.
func New(llmClient llm.Client, cfg config.Config, log *slog.Logger) *AgentRuntime {
	return &AgentRuntime{llmClient: llmClient, cfg: cfg, log: log}
}

// ImplementRequest is a single implementation task.
type ImplementRequest struct {
	Prompt     string
	Repository string
}

// ImplementResult is the outcome of a completed (or aborted) session.
type ImplementResult struct {
	Success    bool
	Summary    string
	Iterations int
}

// Implement runs the agent loop for a single request. ctx cancellation
// aborts the session and propagates into any in-flight tool execution.
func (r *AgentRuntime) Implement(ctx context.Context, req ImplementRequest) (ImplementResult, error) {
	if req.Repository == "" {
		return ImplementResult{}, fmt.Errorf("runtime: repository must not be empty")
	}
	if req.Prompt == "" {
		return ImplementResult{}, fmt.Errorf("runtime: prompt must not be empty")
	}

	registry := buildRegistry(req.Repository, r.cfg)
	sess := newSession(r.llmClient, registry, r.cfg, r.log, req.Prompt)

	r.log.Info("implement session starting", "repository", req.Repository)
	result, err := sess.run(ctx)
	if err != nil {
		r.log.Error("implement session failed", "repository", req.Repository, "error", err)
		return result, err
	}

	r.log.Info("implement session finished",
		"repository", req.Repository,
		"success", result.Success,
		"iterations", result.Iterations,
	)
	return result, nil
}
