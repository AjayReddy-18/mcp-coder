package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListDirectoryTool_ListsFilesAndDirs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "b.txt", "bb")
	writeFile(t, root, "a.txt", "a")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	tool := NewListDirectoryTool(root)
	res, err := tool.Execute(context.Background(), map[string]any{"path": "."})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("Execute: unexpected IsError result: %s", res.Content)
	}

	lines := strings.Split(strings.TrimSpace(res.Content), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3: %q", len(lines), res.Content)
	}
	// Sorted alphabetically: a.txt, b.txt, sub/
	if !strings.HasPrefix(lines[0], "a.txt") {
		t.Errorf("line 0 = %q, want prefix a.txt", lines[0])
	}
	if !strings.HasPrefix(lines[1], "b.txt") {
		t.Errorf("line 1 = %q, want prefix b.txt", lines[1])
	}
	if lines[2] != "sub/" {
		t.Errorf("line 2 = %q, want %q", lines[2], "sub/")
	}
}

func TestListDirectoryTool_EmptyDirectory(t *testing.T) {
	root := t.TempDir()
	tool := NewListDirectoryTool(root)
	res, err := tool.Execute(context.Background(), map[string]any{"path": "."})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.Content != "(empty directory)" {
		t.Errorf("Content = %q, want %q", res.Content, "(empty directory)")
	}
}

func TestListDirectoryTool_RejectsEscapingPath(t *testing.T) {
	root := t.TempDir()
	tool := NewListDirectoryTool(root)
	res, err := tool.Execute(context.Background(), map[string]any{"path": "../"})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for path escaping repo root")
	}
}

func TestListDirectoryTool_NonExistentPath(t *testing.T) {
	root := t.TempDir()
	tool := NewListDirectoryTool(root)
	res, err := tool.Execute(context.Background(), map[string]any{"path": "does-not-exist"})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for non-existent directory")
	}
}
