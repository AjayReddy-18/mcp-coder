package runtime

import (
	"context"
	"fmt"

	"coding-agent/internal/llm"
)

// scriptedClient is a deterministic fake llm.Client that returns a fixed
// sequence of assistant messages, one per Chat call, so the agent loop can
// be tested without a real model.
type scriptedClient struct {
	responses []llm.Message
	calls     int
}

func (s *scriptedClient) Chat(ctx context.Context, messages []llm.Message, toolDefs []llm.ToolDefinition) (llm.Message, error) {
	if s.calls >= len(s.responses) {
		return llm.Message{}, fmt.Errorf("scriptedClient: no scripted response for call %d", s.calls+1)
	}
	reply := s.responses[s.calls]
	s.calls++
	return reply, nil
}

// toolCallMessage builds an assistant message that calls a single tool.
func toolCallMessage(name string, args map[string]any) llm.Message {
	return llm.Message{
		Role:      llm.RoleAssistant,
		ToolCalls: []llm.ToolCall{{Name: name, Arguments: args}},
	}
}
