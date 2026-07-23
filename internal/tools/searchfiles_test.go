package tools

import (
	"context"
	"strings"
	"testing"
)

func TestSearchFilesTool_FindsMatches(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a.go", "package main\nfunc Foo() {}\n")
	writeFile(t, root, "b.go", "package main\nfunc Bar() {}\n")

	tool := NewSearchFilesTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{"pattern": "func Foo"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("Execute: unexpected IsError result: %s", res.Content)
	}
	if !strings.Contains(res.Content, "a.go:2:func Foo() {}") {
		t.Errorf("Content = %q, want a match line for a.go:2", res.Content)
	}
	if strings.Contains(res.Content, "b.go") {
		t.Errorf("Content = %q, should not match b.go", res.Content)
	}
}

func TestSearchFilesTool_NoMatches(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a.go", "package main\n")

	tool := NewSearchFilesTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{"pattern": "nonexistent_symbol_xyz"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.Content != "no matches found" {
		t.Errorf("Content = %q, want %q", res.Content, "no matches found")
	}
}

func TestSearchFilesTool_SkipsGitDirectory(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ".git/objects/some-object", "func Secret() {}\n")
	writeFile(t, root, "main.go", "func Secret() {}\n")

	tool := NewSearchFilesTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{"pattern": "Secret"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if strings.Contains(res.Content, ".git") {
		t.Errorf("Content = %q, should not include matches from .git", res.Content)
	}
	if !strings.Contains(res.Content, "main.go") {
		t.Errorf("Content = %q, want match from main.go", res.Content)
	}
}

func TestSearchFilesTool_InvalidRegexIsToolError(t *testing.T) {
	root := t.TempDir()
	tool := NewSearchFilesTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{"pattern": "("})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for invalid regex")
	}
}

func TestSearchFilesTool_RejectsEscapingPath(t *testing.T) {
	root := t.TempDir()
	tool := NewSearchFilesTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{"pattern": "x", "path": "../"})
	if err != nil {
		t.Fatalf("Execute: unexpected runtime error: %v", err)
	}
	if !res.IsError {
		t.Error("Execute: want IsError=true for path escaping repo root")
	}
}

func TestSearchFilesTool_ScopedToSubdirectory(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sub/a.go", "func Foo() {}\n")
	writeFile(t, root, "other/b.go", "func Foo() {}\n")

	tool := NewSearchFilesTool(root, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{"pattern": "Foo", "path": "sub"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !strings.Contains(res.Content, "sub/a.go") {
		t.Errorf("Content = %q, want match from sub/a.go", res.Content)
	}
	if strings.Contains(res.Content, "other/b.go") {
		t.Errorf("Content = %q, should not include other/b.go when scoped to sub", res.Content)
	}
}
