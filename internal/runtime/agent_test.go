package runtime

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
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

func TestImplement_SerializesCallsToTheSameRepository(t *testing.T) {
	repo := t.TempDir()
	client := newConcurrencyProbeClient()
	rt := New(client, testConfig(10), testLogger())

	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			defer wg.Done()
			rt.Implement(context.Background(), ImplementRequest{Prompt: "x", Repository: repo})
		}()
	}

	// Give both goroutines a fair chance to reach the LLM call; only one
	// should have gotten past the repo lock while the other blocks on it.
	deadline := time.After(time.Second)
	for {
		if client.callCount() >= 1 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("neither call reached Chat within the deadline")
		case <-time.After(5 * time.Millisecond):
		}
	}
	time.Sleep(50 * time.Millisecond)
	if got := client.callCount(); got != 1 {
		t.Errorf("calls reaching Chat while the first session holds the repo lock = %d, want 1", got)
	}

	close(client.release)
	wg.Wait()

	if client.maxInFlight != 1 {
		t.Errorf("maxInFlight = %d, want 1 (same-repository sessions must never overlap)", client.maxInFlight)
	}
	if client.callCount() != 2 {
		t.Errorf("total calls = %d, want 2 (both sessions should eventually run)", client.callCount())
	}
}

func TestImplement_AllowsConcurrentCallsToDifferentRepositories(t *testing.T) {
	client := newConcurrencyProbeClient()
	rt := New(client, testConfig(10), testLogger())

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		repo := t.TempDir()
		wg.Add(1)
		go func() {
			defer wg.Done()
			rt.Implement(context.Background(), ImplementRequest{Prompt: "x", Repository: repo})
		}()
	}

	deadline := time.After(time.Second)
	for {
		client.mu.Lock()
		maxInFlight := client.maxInFlight
		client.mu.Unlock()
		if maxInFlight >= 2 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("two calls on different repositories never ran concurrently")
		case <-time.After(5 * time.Millisecond):
		}
	}

	close(client.release)
	wg.Wait()
}

func TestImplement_ReportsProgressPerToolCall(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		toolCallMessage("write_file", map[string]any{"path": "out.txt", "content": "hi"}),
		toolCallMessage("finish", map[string]any{"summary": "done"}),
	}}

	var mu sync.Mutex
	var messages []string
	progress := func(message string) {
		mu.Lock()
		messages = append(messages, message)
		mu.Unlock()
	}

	rt := New(client, testConfig(10), testLogger())
	if _, err := rt.Implement(context.Background(), ImplementRequest{
		Prompt: "write a file", Repository: repo, Progress: progress,
	}); err != nil {
		t.Fatalf("Implement: unexpected error: %v", err)
	}

	want := []string{"iteration 1: calling write_file", "iteration 2: calling finish"}
	if len(messages) != len(want) {
		t.Fatalf("progress messages = %v, want %v", messages, want)
	}
	for i, w := range want {
		if messages[i] != w {
			t.Errorf("messages[%d] = %q, want %q", i, messages[i], w)
		}
	}
}

func TestImplement_NilProgressIsSafe(t *testing.T) {
	repo := t.TempDir()
	client := &scriptedClient{responses: []llm.Message{
		toolCallMessage("finish", map[string]any{"summary": "done"}),
	}}
	rt := New(client, testConfig(10), testLogger())

	if _, err := rt.Implement(context.Background(), ImplementRequest{Prompt: "x", Repository: repo}); err != nil {
		t.Fatalf("Implement: unexpected error with nil Progress: %v", err)
	}
}
