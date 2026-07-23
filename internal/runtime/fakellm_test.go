package runtime

import (
	"context"
	"fmt"
	"sync"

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

// concurrencyProbeClient blocks every Chat call on release until told to
// proceed, tracking how many calls were ever in flight at once - used to
// prove whether two Implement calls actually ran concurrently or were
// serialized by the runtime's repo lock.
type concurrencyProbeClient struct {
	mu          sync.Mutex
	inFlight    int
	maxInFlight int
	calls       int
	release     chan struct{}
}

func newConcurrencyProbeClient() *concurrencyProbeClient {
	return &concurrencyProbeClient{release: make(chan struct{})}
}

func (c *concurrencyProbeClient) Chat(ctx context.Context, messages []llm.Message, toolDefs []llm.ToolDefinition) (llm.Message, error) {
	c.mu.Lock()
	c.calls++
	c.inFlight++
	if c.inFlight > c.maxInFlight {
		c.maxInFlight = c.inFlight
	}
	c.mu.Unlock()

	<-c.release

	c.mu.Lock()
	c.inFlight--
	c.mu.Unlock()

	return toolCallMessage("finish", map[string]any{"summary": "done"}), nil
}

func (c *concurrencyProbeClient) callCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}
