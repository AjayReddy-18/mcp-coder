package runtime

import (
	"context"
	"fmt"

	"coding-agent/internal/llm"
)

// run drives the agent loop: send the conversation to the LLM, execute any
// tool calls it requests, feed the results back, and repeat until the
// model calls finish() (Result.Terminal), the session stalls, the
// iteration cap is hit, or ctx is cancelled.
func (s *session) run(ctx context.Context) (ImplementResult, error) {
	toolDefs := toolDefinitions(s.registry)

	for iteration := 1; iteration <= s.cfg.MaxIterations; iteration++ {
		if err := ctx.Err(); err != nil {
			return ImplementResult{Iterations: iteration - 1}, err
		}

		reply, err := s.llmClient.Chat(ctx, s.messages, toolDefs)
		if err != nil {
			return ImplementResult{Iterations: iteration - 1}, fmt.Errorf("runtime: chat turn %d: %w", iteration, err)
		}
		s.messages = append(s.messages, reply)

		if len(reply.ToolCalls) == 0 {
			if done, result := s.handleNoToolCall(iteration); done {
				return result, nil
			}
			continue
		}
		s.consecutiveNoToolCalls = 0

		done, result, err := s.executeToolCalls(ctx, reply.ToolCalls, iteration)
		if err != nil {
			return ImplementResult{Iterations: iteration}, err
		}
		if done {
			return result, nil
		}
	}

	return ImplementResult{
		Iterations: s.cfg.MaxIterations,
		Summary:    fmt.Sprintf("reached the %d-iteration limit without calling finish()", s.cfg.MaxIterations),
	}, nil
}

// handleNoToolCall accounts for a turn where the model replied with plain
// text instead of a tool call. It returns done=true once the stall guard
// trips, along with the final result to return from run.
func (s *session) handleNoToolCall(iteration int) (done bool, result ImplementResult) {
	s.consecutiveNoToolCalls++
	if s.consecutiveNoToolCalls >= maxConsecutiveNoToolCalls {
		return true, ImplementResult{
			Iterations: iteration,
			Summary:    "agent stalled: model responded with plain text instead of a tool call twice in a row",
		}
	}
	s.messages = append(s.messages, llm.Message{Role: llm.RoleUser, Content: nudgeMessage})
	return false, ImplementResult{}
}

// executeToolCalls runs every tool call from one assistant turn, in order
// (Ollama's tool results are matched back by order, not by ID), appending
// a tool-role message per result. It returns done=true if a terminal
// result (finish) was seen or the bad-call stall guard tripped.
func (s *session) executeToolCalls(ctx context.Context, calls []llm.ToolCall, iteration int) (done bool, result ImplementResult, err error) {
	for _, call := range calls {
		s.reportProgress(fmt.Sprintf("iteration %d: calling %s", iteration, call.Name))

		toolResult, dispatchErr := dispatch(ctx, s.registry, call)
		if dispatchErr != nil {
			return false, ImplementResult{}, dispatchErr
		}

		s.messages = append(s.messages, llm.Message{
			Role:     llm.RoleTool,
			ToolName: call.Name,
			Content:  toolResult.Content,
		})

		if toolResult.IsError {
			s.consecutiveBadCalls++
			if s.consecutiveBadCalls >= maxConsecutiveBadCalls {
				return true, ImplementResult{
					Iterations: iteration,
					Summary:    fmt.Sprintf("agent stalled: %d consecutive failing tool calls", s.consecutiveBadCalls),
				}, nil
			}
			continue
		}
		s.consecutiveBadCalls = 0

		if toolResult.Terminal {
			return true, ImplementResult{Success: true, Summary: toolResult.Content, Iterations: iteration}, nil
		}
	}
	return false, ImplementResult{}, nil
}
