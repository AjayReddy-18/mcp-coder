package runtime

import (
	"log/slog"

	"coding-agent/internal/config"
	"coding-agent/internal/llm"
	"coding-agent/internal/tools"
)

// maxConsecutiveNoToolCalls bounds how many times in a row the model may
// respond with plain text instead of a tool call before the session is
// aborted as stalled.
const maxConsecutiveNoToolCalls = 2

// maxConsecutiveBadCalls bounds how many times in a row a tool call may
// fail (unknown tool, bad arguments, execution error) before the session
// is aborted as stalled, protecting against an infinite bad-call cycle.
const maxConsecutiveBadCalls = 3

// session holds the mutable state of a single implement() conversation.
// It is created fresh per Implement call and never shared across calls.
type session struct {
	llmClient llm.Client
	registry  *tools.Registry
	cfg       config.Config
	log       *slog.Logger
	messages  []llm.Message

	// progress, if non-nil, is called once per tool call with a short
	// human-readable status message - the runtime's only hook for
	// reporting liveness during a long session. It has no opinion on how
	// (or whether) that message reaches anyone; internal/mcp is what
	// turns it into an MCP progress notification, when the client asked
	// for one.
	progress func(message string)

	consecutiveNoToolCalls int
	consecutiveBadCalls    int
}

func newSession(llmClient llm.Client, registry *tools.Registry, cfg config.Config, log *slog.Logger, prompt string, progress func(string)) *session {
	return &session{
		llmClient: llmClient,
		registry:  registry,
		cfg:       cfg,
		log:       log,
		progress:  progress,
		messages: []llm.Message{
			{Role: llm.RoleSystem, Content: systemPrompt},
			{Role: llm.RoleUser, Content: prompt},
		},
	}
}

// reportProgress calls the session's progress hook, if one was given.
func (s *session) reportProgress(message string) {
	if s.progress != nil {
		s.progress(message)
	}
}
