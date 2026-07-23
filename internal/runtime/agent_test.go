package runtime

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"coding-agent/internal/config"
	"coding-agent/internal/llm"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testConfig(maxIterations int) config.Config {
	return config.Config{
		MaxIterations:      maxIterations,
		MaxToolOutputBytes: 10_000,
		ToolTimeout:        5 * time.Second,
	}
}

func TestImplement_MultiStepSuccess(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		toolCallMessage("write_file", map[string]any{"path": "out.txt", "content": "hi"}),
		toolCallMessage("finish", map[string]any{"summary": "wrote out.txt"}),
	}}

	rt := New(client, testConfig(10), testLogger())
	result, err := rt.Implement(context.Background(), ImplementRequest{Prompt: "write a file", Repository: repo})
	if err != nil {
		t.Fatalf("Implement: unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("Success = false, want true (summary: %q)", result.Summary)
	}
	if result.Summary != "wrote out.txt" {
		t.Errorf("Summary = %q, want %q", result.Summary, "wrote out.txt")
	}
	if result.Iterations != 2 {
		t.Errorf("Iterations = %d, want 2", result.Iterations)
	}

	got, err := os.ReadFile(filepath.Join(repo, "out.txt"))
	if err != nil || string(got) != "hi" {
		t.Errorf("out.txt content = %q, %v; want %q, nil", got, err, "hi")
	}
	if client.calls != 2 {
		t.Errorf("Chat called %d times, want exactly 2", client.calls)
	}
}

func TestImplement_UnknownToolStallsAfterConsecutiveFailures(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		toolCallMessage("nonexistent_tool", nil),
		toolCallMessage("nonexistent_tool", nil),
		toolCallMessage("nonexistent_tool", nil),
	}}

	rt := New(client, testConfig(10), testLogger())
	result, err := rt.Implement(context.Background(), ImplementRequest{Prompt: "do something", Repository: repo})
	if err != nil {
		t.Fatalf("Implement: unexpected error: %v", err)
	}
	if result.Success {
		t.Error("Success = true, want false for a stalled session")
	}
	if result.Iterations != 3 {
		t.Errorf("Iterations = %d, want 3", result.Iterations)
	}
	if client.calls != 3 {
		t.Errorf("Chat called %d times, want exactly 3 (stall guard should stop further calls)", client.calls)
	}
}

func TestImplement_NoToolCallStallsAfterTwoPlainTextReplies(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		{Role: llm.RoleAssistant, Content: "Let me think about this."},
		{Role: llm.RoleAssistant, Content: "Still thinking."},
	}}

	rt := New(client, testConfig(10), testLogger())
	result, err := rt.Implement(context.Background(), ImplementRequest{Prompt: "do something", Repository: repo})
	if err != nil {
		t.Fatalf("Implement: unexpected error: %v", err)
	}
	if result.Success {
		t.Error("Success = true, want false for a stalled session")
	}
	if client.calls != 2 {
		t.Errorf("Chat called %d times, want exactly 2 (stall guard should stop further calls)", client.calls)
	}
}

func TestImplement_IterationCapReached(t *testing.T) {
	repo := t.TempDir()
	listCall := toolCallMessage("list_directory", map[string]any{"path": "."})
	client := &scriptedClient{responses: []llm.Message{listCall, listCall}}

	rt := New(client, testConfig(2), testLogger())
	result, err := rt.Implement(context.Background(), ImplementRequest{Prompt: "explore", Repository: repo})
	if err != nil {
		t.Fatalf("Implement: unexpected error: %v", err)
	}
	if result.Success {
		t.Error("Success = true, want false when the iteration cap is hit")
	}
	if result.Iterations != 2 {
		t.Errorf("Iterations = %d, want 2", result.Iterations)
	}
}

func TestImplement_ContextCancellationAbortsWithoutCallingLLM(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{toolCallMessage("finish", map[string]any{"summary": "done"})}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	rt := New(client, testConfig(10), testLogger())
	result, err := rt.Implement(ctx, ImplementRequest{Prompt: "do something", Repository: repo})
	if err == nil {
		t.Fatal("Implement: want error for a pre-cancelled context, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if result.Iterations != 0 {
		t.Errorf("Iterations = %d, want 0", result.Iterations)
	}
	if client.calls != 0 {
		t.Errorf("Chat called %d times, want 0 for a pre-cancelled context", client.calls)
	}
}

func TestImplement_RejectsEmptyRepositoryOrPrompt(t *testing.T) {
	rt := New(&scriptedClient{}, testConfig(10), testLogger())

	if _, err := rt.Implement(context.Background(), ImplementRequest{Prompt: "x", Repository: ""}); err == nil {
		t.Error("Implement: want error for empty repository")
	}
	if _, err := rt.Implement(context.Background(), ImplementRequest{Prompt: "", Repository: t.TempDir()}); err == nil {
		t.Error("Implement: want error for empty prompt")
	}
}

func TestImplement_CanRunTerminalAndInspectGitDiff(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		toolCallMessage("run_terminal", map[string]any{"command": "echo hi > out.txt"}),
		toolCallMessage("git_diff", nil),
		toolCallMessage("finish", map[string]any{"summary": "created out.txt"}),
	}}

	rt := New(client, testConfig(10), testLogger())
	result, err := rt.Implement(context.Background(), ImplementRequest{Prompt: "create a file", Repository: repo})
	if err != nil {
		t.Fatalf("Implement: unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("Success = false, want true (summary: %q)", result.Summary)
	}
	if _, statErr := os.Stat(filepath.Join(repo, "out.txt")); statErr != nil {
		t.Errorf("expected out.txt to exist after run_terminal: %v", statErr)
	}
}
