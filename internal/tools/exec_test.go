package tools

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRunCommand_CapturesStdoutAndStderr(t *testing.T) {
	root := t.TempDir()
	output, exitCode, err := runCommand(context.Background(), root, time.Second, "/bin/sh", "-c", "echo out; echo err 1>&2")
	if err != nil {
		t.Fatalf("runCommand: unexpected error: %v", err)
	}
	if exitCode != 0 {
		t.Errorf("exitCode = %d, want 0", exitCode)
	}
	if !strings.Contains(output, "out") || !strings.Contains(output, "err") {
		t.Errorf("output = %q, want both stdout and stderr captured", output)
	}
}

func TestRunCommand_NonZeroExitIsNotAnError(t *testing.T) {
	root := t.TempDir()
	_, exitCode, err := runCommand(context.Background(), root, time.Second, "/bin/sh", "-c", "exit 7")
	if err != nil {
		t.Fatalf("runCommand: unexpected error: %v", err)
	}
	if exitCode != 7 {
		t.Errorf("exitCode = %d, want 7", exitCode)
	}
}

func TestRunCommand_RunsInGivenDirectory(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "marker.txt", "present")

	output, _, err := runCommand(context.Background(), root, time.Second, "/bin/sh", "-c", "ls")
	if err != nil {
		t.Fatalf("runCommand: unexpected error: %v", err)
	}
	if !strings.Contains(output, "marker.txt") {
		t.Errorf("output = %q, want it to include marker.txt (command should run in dir)", output)
	}
}

func TestRunCommand_TimeoutReturnsError(t *testing.T) {
	root := t.TempDir()
	_, _, err := runCommand(context.Background(), root, 50*time.Millisecond, "/bin/sh", "-c", "sleep 5")
	if err == nil {
		t.Fatal("runCommand: want error for a command exceeding its timeout")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestRunCommand_ParentCancellationReturnsError(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _, err := runCommand(ctx, root, time.Second, "/bin/sh", "-c", "echo hi")
	if err == nil {
		t.Fatal("runCommand: want error for a pre-cancelled parent context")
	}
}
