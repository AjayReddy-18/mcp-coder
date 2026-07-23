package tools

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// initGitRepo creates a git repo at root with one committed file, returning
// nothing - callers then mutate files to produce a diff.
func initGitRepo(t *testing.T, root string) {
	t.Helper()
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(cmd.Env,
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	writeFile(t, root, "tracked.txt", "original\n")
	run("init", "-q")
	run("add", "tracked.txt")
	run("commit", "-q", "-m", "initial")
}

func TestGitDiffTool_NoChanges(t *testing.T) {
	root := t.TempDir()
	initGitRepo(t, root)

	tool := NewGitDiffTool(root, time.Second, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.Content != "(no changes)" {
		t.Errorf("Content = %q, want %q", res.Content, "(no changes)")
	}
}

func TestGitDiffTool_ShowsUnstagedChanges(t *testing.T) {
	root := t.TempDir()
	initGitRepo(t, root)
	writeFile(t, root, "tracked.txt", "modified\n")

	tool := NewGitDiffTool(root, time.Second, 10_000)
	res, err := tool.Execute(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !strings.Contains(res.Content, "-original") || !strings.Contains(res.Content, "+modified") {
		t.Errorf("Content = %q, want a diff showing original -> modified", res.Content)
	}
}

func TestGitDiffTool_StagedOnlyShowsStagedChanges(t *testing.T) {
	root := t.TempDir()
	initGitRepo(t, root)
	writeFile(t, root, "tracked.txt", "modified\n")

	tool := NewGitDiffTool(root, time.Second, 10_000)

	unstaged, err := tool.Execute(context.Background(), map[string]any{"staged": true})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if unstaged.Content != "(no changes)" {
		t.Errorf("staged diff before `git add` = %q, want %q", unstaged.Content, "(no changes)")
	}

	cmd := exec.Command("git", "add", "tracked.txt")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}

	staged, err := tool.Execute(context.Background(), map[string]any{"staged": true})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !strings.Contains(staged.Content, "+modified") {
		t.Errorf("staged diff after `git add` = %q, want it to show the change", staged.Content)
	}
}
