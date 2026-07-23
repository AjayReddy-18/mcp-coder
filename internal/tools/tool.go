// Package tools defines the Tool abstraction the agent runtime dispatches
// to, and the concrete tools (filesystem, terminal, git, tests, finish)
// the LLM is allowed to invoke. The runtime never touches the filesystem,
// a shell, or git directly - it only ever calls Tool.Execute.
package tools

import "context"

// Tool is a single capability the LLM can invoke by name. Implementations
// must be safe for concurrent use if the same Tool instance is shared
// across sessions.
type Tool interface {
	// Name is the identifier the LLM uses to call this tool. It must be
	// unique within a Registry.
	Name() string

	// Description is shown to the LLM to explain what the tool does and
	// when to use it.
	Description() string

	// Parameters describes the tool's arguments as a JSON Schema object,
	// used both to advertise the tool to the LLM and to validate incoming
	// tool calls before execution.
	Parameters() ParamSchema

	// Execute runs the tool with the given arguments, which have already
	// been validated against Parameters(). Implementations must respect
	// ctx cancellation/timeouts for any long-running work.
	Execute(ctx context.Context, args map[string]any) (Result, error)
}

// Result is what a Tool hands back to the agent loop after execution.
type Result struct {
	// Content is fed back into the conversation as the tool's output.
	Content string

	// IsError marks the result as a failure the LLM should see and can
	// attempt to recover from (e.g. a bad path, a failing test). It is
	// distinct from the error return of Execute, which signals a runtime
	// fault rather than a tool-level failure.
	IsError bool

	// Terminal signals that the agent loop should stop after this result.
	// Only the finish tool sets this; the loop checks this field rather
	// than special-casing any tool name.
	Terminal bool
}
