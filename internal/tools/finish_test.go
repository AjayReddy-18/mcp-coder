package tools

import (
	"context"
	"testing"
)

func TestFinishTool_ReturnsTerminalResult(t *testing.T) {
	tool := NewFinishTool()
	res, err := tool.Execute(context.Background(), map[string]any{"summary": "did the thing"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !res.Terminal {
		t.Error("Execute: want Terminal=true")
	}
	if res.Content != "did the thing" {
		t.Errorf("Content = %q, want %q", res.Content, "did the thing")
	}
}

func TestFinishTool_MissingSummaryIsToolError(t *testing.T) {
	tool := NewFinishTool()
	res, err := tool.Execute(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for missing summary")
	}
	if res.Terminal {
		t.Error("Execute: a tool-error result must not also be Terminal")
	}
}
