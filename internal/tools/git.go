package tools

import (
	"context"
	"fmt"
	"time"
)

// GitDiffTool shows the current git diff of a sandboxed repository.
type GitDiffTool struct {
	repoRoot       string
	timeout        time.Duration
	maxOutputBytes int
}

// NewGitDiffTool returns a git_diff tool scoped to repoRoot.
func NewGitDiffTool(repoRoot string, timeout time.Duration, maxOutputBytes int) *GitDiffTool {
	return &GitDiffTool{repoRoot: repoRoot, timeout: timeout, maxOutputBytes: maxOutputBytes}
}

func (t *GitDiffTool) Name() string { return "git_diff" }

func (t *GitDiffTool) Description() string {
	return "Show the repository's current git diff (unstaged changes by default, or staged " +
		"changes if staged=true). Useful for reviewing your own edits before calling finish."
}

func (t *GitDiffTool) Parameters() ParamSchema {
	return ObjectSchema(nil, map[string]PropertySchema{
		"staged": {Type: "boolean", Description: "Show staged changes instead of unstaged (default false)"},
	})
}

func (t *GitDiffTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	gitArgs := []string{"diff"}
	if staged, _ := args["staged"].(bool); staged {
		gitArgs = append(gitArgs, "--staged")
	}

	output, exitCode, err := runCommand(ctx, t.repoRoot, t.timeout, "git", gitArgs...)
	if err != nil {
		return Result{}, err
	}
	if exitCode != 0 {
		return Result{Content: fmt.Sprintf("git diff failed (exit code %d):\n%s", exitCode, output), IsError: true}, nil
	}
	if output == "" {
		return Result{Content: "(no changes)"}, nil
	}
	return Result{Content: truncate(output, t.maxOutputBytes)}, nil
}
