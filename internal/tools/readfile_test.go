package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestReadFileTool_ReadsWholeFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "hello.txt", "line1\nline2\nline3")

	tool := NewReadFileTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{"path": "hello.txt"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("Execute: unexpected IsError result: %s", res.Content)
	}
	if res.Content != "line1\nline2\nline3" {
		t.Errorf("Content = %q, want full file", res.Content)
	}
}

func TestReadFileTool_OffsetAndLimit(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "hello.txt", "line1\nline2\nline3\nline4")

	tool := NewReadFileTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{
		"path": "hello.txt", "offset": float64(1), "limit": float64(2),
	})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.Content != "line2\nline3" {
		t.Errorf("Content = %q, want %q", res.Content, "line2\nline3")
	}
}

func TestReadFileTool_MissingPathIsToolError(t *testing.T) {
	root := t.TempDir()
	tool := NewReadFileTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for missing path")
	}
}

func TestReadFileTool_RejectsEscapingPath(t *testing.T) {
	root := t.TempDir()
	tool := NewReadFileTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{"path": "../outside.txt"})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for path escaping repo root")
	}
}

func TestReadFileTool_TruncatesLargeFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "big.txt", string(make([]byte, 1000)))

	tool := NewReadFileTool(root, 100)
	res, err := tool.Execute(context.Background(), map[string]any{"path": "big.txt"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if len(res.Content) <= 100 {
		t.Errorf("Content length = %d, want truncation marker appended beyond 100 bytes", len(res.Content))
	}
}

// writeFile is a small test helper shared across tool tests.
func writeFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	full := filepath.Join(root, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
