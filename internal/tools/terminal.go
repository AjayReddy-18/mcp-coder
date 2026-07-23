package tools

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// RunTerminalTool runs a shell command inside a sandboxed repository.
type RunTerminalTool struct {
	repoRoot       string
	timeout        time.Duration
	maxOutputBytes int
	denylist       []string
}

// NewRunTerminalTool returns a run_terminal tool scoped to repoRoot.
// denylist holds command substrings that are refused outright.
func NewRunTerminalTool(repoRoot string, timeout time.Duration, maxOutputBytes int, denylist []string) *RunTerminalTool {
	return &RunTerminalTool{repoRoot: repoRoot, timeout: timeout, maxOutputBytes: maxOutputBytes, denylist: denylist}
}

func (t *RunTerminalTool) Name() string { return "run_terminal" }

func (t *RunTerminalTool) Description() string {
	return "Run a shell command in the repository root, via /bin/sh -c. Use for builds, " +
		"linters, package installs, or anything not covered by a more specific tool."
}

func (t *RunTerminalTool) Parameters() ParamSchema {
	return ObjectSchema([]string{"command"}, map[string]PropertySchema{
		"command": {Type: "string", Description: "Shell command to execute"},
	})
}

func (t *RunTerminalTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	command, err := requiredString(args, "command")
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}
	if blocked := matchesDenylist(command, t.denylist); blocked != "" {
		return Result{Content: fmt.Sprintf("command blocked by policy (matches %q)", blocked), IsError: true}, nil
	}

	output, exitCode, err := runCommand(ctx, t.repoRoot, t.timeout, "/bin/sh", "-c", command)
	if err != nil {
		return Result{}, err
	}

	result := truncate(output, t.maxOutputBytes)
	if exitCode != 0 {
		return Result{Content: fmt.Sprintf("exit code %d\n%s", exitCode, result), IsError: true}, nil
	}
	return Result{Content: result}, nil
}

// matchesDenylist returns the first denylist pattern found in command, or
// "" if none match.
func matchesDenylist(command string, denylist []string) string {
	for _, pattern := range denylist {
		if pattern != "" && strings.Contains(command, pattern) {
			return pattern
		}
	}
	return ""
}
