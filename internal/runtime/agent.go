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
	"path/filepath"

	"coding-agent/internal/config"
	"coding-agent/internal/llm"
	"coding-agent/pkg/keyedmutex"
)

// AgentRuntime executes implementation tasks against a repository, one
// isolated Session per call. Calls targeting the same repository are
// serialized via repoLocks - two agents editing/committing in the same
// working tree concurrently would corrupt each other's work - while calls
// on different repositories run fully in parallel.
type AgentRuntime struct {
	llmClient llm.Client
	cfg       config.Config
	log       *slog.Logger
	repoLocks *keyedmutex.Map
}

// New returns an AgentRuntime backed by the given LLM client.
func New(llmClient llm.Client, cfg config.Config, log *slog.Logger) *AgentRuntime {
	return &AgentRuntime{llmClient: llmClient, cfg: cfg, log: log, repoLocks: keyedmutex.New()}
}

// ImplementRequest is a single implementation task.
type ImplementRequest struct {
	Prompt     string
	Repository string

	// Progress, if non-nil, is called once per tool call with a short
	// status message, letting the caller report liveness during a long
	// session. It is entirely optional; nil means no reporting.
	Progress func(message string)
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

	absRepo, err := filepath.Abs(req.Repository)
	if err != nil {
		return ImplementResult{}, fmt.Errorf("runtime: resolving repository path: %w", err)
	}

	unlock := r.repoLocks.Lock(absRepo)
	defer unlock()

	registry := buildRegistry(absRepo, r.cfg)
	sess := newSession(r.llmClient, registry, r.cfg, r.log, req.Prompt, req.Progress)

	r.log.Info("implement session starting", "repository", absRepo)
	result, err := sess.run(ctx)
	if err != nil {
		r.log.Error("implement session failed", "repository", absRepo, "error", err)
		return result, err
	}

	r.log.Info("implement session finished",
		"repository", absRepo,
		"success", result.Success,
		"iterations", result.Iterations,
	)
	return result, nil
}
