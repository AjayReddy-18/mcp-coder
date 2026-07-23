package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileTool_CreatesFileAndParentDirs(t *testing.T) {
	root := t.TempDir()
	tool := NewWriteFileTool(root)

	res, err := tool.Execute(context.Background(), map[string]any{
		"path": "nested/dir/out.txt", "content": "hello world",
	})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("Execute: unexpected IsError result: %s", res.Content)
	}

	got, err := os.ReadFile(filepath.Join(root, "nested", "dir", "out.txt"))
	if err != nil {
		t.Fatalf("reading written file: %v", err)
	}
	if string(got) != "hello world" {
		t.Errorf("file content = %q, want %q", got, "hello world")
	}
}

func TestWriteFileTool_OverwritesExistingFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "existing.txt", "old content")

	tool := NewWriteFileTool(root)
	if _, err := tool.Execute(context.Background(), map[string]any{
		"path": "existing.txt", "content": "new content",
	}); err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}

	got, _ := os.ReadFile(filepath.Join(root, "existing.txt"))
	if string(got) != "new content" {
		t.Errorf("file content = %q, want %q", got, "new content")
	}
}

func TestWriteFileTool_RejectsEscapingPath(t *testing.T) {
	root := t.TempDir()
	tool := NewWriteFileTool(root)

	res, err := tool.Execute(context.Background(), map[string]any{
		"path": "../escape.txt", "content": "malicious",
	})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for path escaping repo root")
	}
	if _, statErr := os.Stat(filepath.Join(filepath.Dir(root), "escape.txt")); statErr == nil {
		t.Error("Execute: escaping write should not have created a file outside the repo root")
	}
}

func TestWriteFileTool_MissingPathIsToolError(t *testing.T) {
	root := t.TempDir()
	tool := NewWriteFileTool(root)
	res, err := tool.Execute(context.Background(), map[string]any{"content": "x"})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for missing path")
	}
}
