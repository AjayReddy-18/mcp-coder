package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRunTerminalTool_RunsInRepoRoot(t *testing.T) {
	root := t.TempDir()
	tool := NewRunTerminalTool(root, time.Second, 10_000, nil)

	res, err := tool.Execute(context.Background(), map[string]any{"command": "pwd"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("Execute: unexpected IsError result: %s", res.Content)
	}

	evalRoot, _ := filepath.EvalSymlinks(root)
	if got := res.Content[:len(res.Content)-1]; got != evalRoot { // trim trailing newline from pwd
		t.Errorf("pwd output = %q, want %q", got, evalRoot)
	}
}

func TestRunTerminalTool_NonZeroExitIsToolError(t *testing.T) {
	root := t.TempDir()
	tool := NewRunTerminalTool(root, time.Second, 10_000, nil)

	res, err := tool.Execute(context.Background(), map[string]any{"command": "exit 3"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for non-zero exit")
	}
}

func TestRunTerminalTool_DenylistBlocksCommand(t *testing.T) {
	root := t.TempDir()
	tool := NewRunTerminalTool(root, time.Second, 10_000, []string{"rm -rf /"})

	res, err := tool.Execute(context.Background(), map[string]any{"command": "rm -rf / --no-preserve-root"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for a denylisted command")
	}
}

func TestRunTerminalTool_MissingCommandIsToolError(t *testing.T) {
	root := t.TempDir()
	tool := NewRunTerminalTool(root, time.Second, 10_000, nil)

	res, err := tool.Execute(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for missing command")
	}
}

func TestRunTerminalTool_TimeoutPropagatesAsError(t *testing.T) {
	root := t.TempDir()
	tool := NewRunTerminalTool(root, 50*time.Millisecond, 10_000, nil)

	_, err := tool.Execute(context.Background(), map[string]any{"command": "sleep 5"})
	if err == nil {
		t.Fatal("Execute: want error for a command exceeding its timeout")
	}
}

func TestRunTerminalTool_CanCreateFilesInRepo(t *testing.T) {
	root := t.TempDir()
	tool := NewRunTerminalTool(root, time.Second, 10_000, nil)

	if _, err := tool.Execute(context.Background(), map[string]any{"command": "echo hi > created.txt"}); err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "created.txt")); err != nil {
		t.Errorf("expected created.txt in repo root: %v", err)
	}
}
