// Package mcp is the transport layer: it exposes exactly one MCP tool,
// implement(), and delegates all real work to an *runtime.AgentRuntime.
// Nothing Cursor- or IDE-specific lives here, and nothing here knows about
// Ollama, the tool-calling loop, or the filesystem - that's the runtime's
// job.
package mcp

import (
	"context"
	"fmt"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"coding-agent/internal/runtime"
)

// implementArgs are the arguments an MCP client supplies to the implement()
// tool.
type implementArgs struct {
	Prompt     string `json:"prompt" jsonschema:"the software implementation task to perform"`
	Repository string `json:"repository" jsonschema:"absolute path to the target git repository"`
}

// NewServer builds an MCP server exposing exactly one tool, implement(),
// backed by agent. Every other capability (read_file, run_terminal, git_diff,
// ...) is internal to the runtime and never visible over MCP.
func NewServer(agent *runtime.AgentRuntime, impl *sdkmcp.Implementation) *sdkmcp.Server {
	server := sdkmcp.NewServer(impl, nil)

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name: "implement",
		Description: "Delegate a software implementation task to the local coding agent. " +
			"The agent will read/write files, run commands, and inspect git state within the " +
			"given repository to complete the task.",
	}, implementHandler(agent))

	return server
}

// implementHandler adapts AgentRuntime.Implement to the MCP tool handler
// shape. A non-nil error here is a real fault (e.g. the agent runtime
// couldn't even start); a session that ran but didn't succeed (stalled,
// hit the iteration cap) is reported as a successful call whose result
// carries IsError=true, per MCP guidance: tool-level failures belong in
// the result content, not as protocol errors, so the caller can see what
// happened rather than just getting a generic failure.
func implementHandler(agent *runtime.AgentRuntime) sdkmcp.ToolHandlerFor[implementArgs, any] {
	return func(ctx context.Context, req *sdkmcp.CallToolRequest, args implementArgs) (*sdkmcp.CallToolResult, any, error) {
		result, err := agent.Implement(ctx, runtime.ImplementRequest{
			Prompt:     args.Prompt,
			Repository: args.Repository,
			Progress:   progressReporter(ctx, req),
		})
		if err != nil {
			return nil, nil, fmt.Errorf("implement: %w", err)
		}

		text := result.Summary
		if text == "" {
			text = "implement() finished without a summary"
		}
		return &sdkmcp.CallToolResult{
			Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: text}},
			IsError: !result.Success,
		}, nil, nil
	}
}

// progressReporter returns a function that forwards runtime progress
// messages to the client as MCP progress notifications, or nil if the
// client didn't supply a progress token with this call - a progress
// notification is only meaningful in relation to a token the client gave
// us, so there's nothing valid to send without one.
func progressReporter(ctx context.Context, req *sdkmcp.CallToolRequest) func(string) {
	token := req.Params.GetProgressToken()
	if token == nil {
		return nil
	}

	var sequence float64
	return func(message string) {
		sequence++
		// Best-effort: a failed notification shouldn't abort the session.
		_ = req.Session.NotifyProgress(ctx, &sdkmcp.ProgressNotificationParams{
			ProgressToken: token,
			Message:       message,
			Progress:      sequence,
		})
	}
}
