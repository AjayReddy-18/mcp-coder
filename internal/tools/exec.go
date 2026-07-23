package tools

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"
)

// runCommand executes name with args in dir, capturing combined
// stdout+stderr, bounded by timeout. exec.CommandContext kills the process
// if the timeout fires or the parent ctx is cancelled.
//
// A non-zero exit code is reported via exitCode, not err: a failing test
// run or a linter finding issues is a normal, informative outcome the LLM
// should see, not a runtime fault. err is reserved for cases where the
// command couldn't be run at all (bad binary, permission error) or the
// context was cancelled/timed out.
func runCommand(ctx context.Context, dir string, timeout time.Duration, name string, args ...string) (output string, exitCode int, err error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	runErr := cmd.Run()
	if ctx.Err() != nil {
		return buf.String(), -1, ctx.Err()
	}
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			return buf.String(), exitErr.ExitCode(), nil
		}
		return buf.String(), -1, runErr
	}
	return buf.String(), 0, nil
}
