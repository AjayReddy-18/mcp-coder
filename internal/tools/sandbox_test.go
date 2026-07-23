package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolvePath_AllowsNestedPath(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a", "b"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := ResolvePath(root, "a/b/c.txt")
	if err != nil {
		t.Fatalf("ResolvePath: unexpected error: %v", err)
	}
	want, _ := filepath.EvalSymlinks(root)
	want = filepath.Join(want, "a", "b", "c.txt")
	if got != want {
		t.Errorf("ResolvePath = %q, want %q", got, want)
	}
}

func TestResolvePath_RejectsParentTraversal(t *testing.T) {
	root := t.TempDir()

	if _, err := ResolvePath(root, "../escape.txt"); err == nil {
		t.Error("ResolvePath: want error for '../escape.txt', got nil")
	}
	if _, err := ResolvePath(root, "a/../../escape.txt"); err == nil {
		t.Error("ResolvePath: want error for nested traversal, got nil")
	}
}

func TestResolvePath_TreatsAbsoluteInputAsRelativeToRoot(t *testing.T) {
	// filepath.Join does not let an absolute second argument override the
	// first, so an absolute-looking user path is sandboxed under root
	// rather than escaping it - this pins down that safe behavior.
	root := t.TempDir()

	got, err := ResolvePath(root, "/etc/passwd")
	if err != nil {
		t.Fatalf("ResolvePath: unexpected error: %v", err)
	}
	evalRoot, _ := filepath.EvalSymlinks(root)
	want := filepath.Join(evalRoot, "etc", "passwd")
	if got != want {
		t.Errorf("ResolvePath = %q, want %q (contained under root)", got, want)
	}
}

func TestResolvePath_RejectsSymlinkEscape(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks require elevated privileges on windows")
	}

	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	linkPath := filepath.Join(root, "link")
	if err := os.Symlink(outside, linkPath); err != nil {
		t.Fatal(err)
	}

	if _, err := ResolvePath(root, "link/secret.txt"); err == nil {
		t.Error("ResolvePath: want error for symlink escaping repository root, got nil")
	}
}

func TestResolvePath_RejectsEmptyPath(t *testing.T) {
	root := t.TempDir()
	if _, err := ResolvePath(root, ""); err == nil {
		t.Error("ResolvePath: want error for empty path, got nil")
	}
}

func TestResolvePath_AllowsRepoRootItself(t *testing.T) {
	root := t.TempDir()
	got, err := ResolvePath(root, ".")
	if err != nil {
		t.Fatalf("ResolvePath: unexpected error: %v", err)
	}
	want, _ := filepath.EvalSymlinks(root)
	if got != want {
		t.Errorf("ResolvePath = %q, want %q", got, want)
	}
}
