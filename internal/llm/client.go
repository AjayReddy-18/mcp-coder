// Package llm defines a provider-agnostic interface to a chat-completion
// model that supports tool calling. internal/ollama is the implementation
// used today; this seam is what would let a different backend be swapped
// in later without touching the agent runtime.
package llm

import (
	"context"

	"coding-agent/internal/tools"
)

// Client sends a conversation plus the tools available to the model and
// gets back the model's next turn.
type Client interface {
	Chat(ctx context.Context, messages []Message, toolDefs []ToolDefinition) (Message, error)
}

// Role identifies who authored a Message.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message is one turn in a conversation.
type Message struct {
	Role Role

	// Content is the message text. For assistant messages that only call
	// tools, this is typically empty.
	Content string

	// ToolCalls is set on assistant messages that invoke one or more
	// tools.
	ToolCalls []ToolCall

	// ToolName identifies which tool produced Content, for Role == RoleTool
	// messages.
	ToolName string
}

// ToolCall is a single tool invocation requested by the model. Arguments
// is already a decoded JSON object, not a string the caller needs to
// unmarshal further.
type ToolCall struct {
	Name      string
	Arguments map[string]any
}

// ToolDefinition advertises a callable tool to the model.
type ToolDefinition struct {
	Name        string
	Description string
	Parameters  tools.ParamSchema
}
