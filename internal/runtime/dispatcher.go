package runtime

import (
	"context"
	"fmt"

	"coding-agent/internal/llm"
	"coding-agent/internal/tools"
)

// dispatch executes a single tool call against the registry. Unknown tool
// names and ordinary execution errors become an IsError tools.Result the
// model can see and react to in its next turn, rather than aborting the
// session. The one exception is context cancellation/deadline: that is
// returned as an error so the session aborts instead of being treated as
// a recoverable tool failure the model could retry into an infinite loop.
func dispatch(ctx context.Context, registry *tools.Registry, call llm.ToolCall) (tools.Result, error) {
	tool, ok := registry.Get(call.Name)
	if !ok {
		return tools.Result{Content: fmt.Sprintf("unknown tool %q", call.Name), IsError: true}, nil
	}

	result, err := tool.Execute(ctx, call.Arguments)
	if err != nil {
		if ctx.Err() != nil {
			return tools.Result{}, ctx.Err()
		}
		return tools.Result{Content: fmt.Sprintf("tool %q failed: %v", call.Name, err), IsError: true}, nil
	}
	return result, nil
}
