package tools

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunTestsTool_AutoDetectsGoModule(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example\n\ngo 1.25\n")

	got, err := detectTestCommand(root)
	if err != nil {
		t.Fatalf("detectTestCommand: unexpected error: %v", err)
	}
	if got != "go test ./..." {
		t.Errorf("detectTestCommand = %q, want %q", got, "go test ./...")
	}
}

func TestRunTestsTool_NoMarkerFilesIsToolError(t *testing.T) {
	root := t.TempDir()
	tool := NewRunTestsTool(root, time.Second, 10_000)

	res, err := tool.Execute(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true when no test command can be detected")
	}
}

func TestRunTestsTool_ExplicitCommandOverridesDetection(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example\n\ngo 1.25\n")
	tool := NewRunTestsTool(root, time.Second, 10_000)

	res, err := tool.Execute(context.Background(), map[string]any{"command": "echo custom-ran"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("Execute: unexpected IsError result: %s", res.Content)
	}
	if !strings.Contains(res.Content, "custom-ran") {
		t.Errorf("Content = %q, want it to reflect the explicit command", res.Content)
	}
}

func TestRunTestsTool_NonZeroExitIsToolError(t *testing.T) {
	root := t.TempDir()
	tool := NewRunTestsTool(root, time.Second, 10_000)

	res, err := tool.Execute(context.Background(), map[string]any{"command": "exit 1"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for a failing test command")
	}
}
