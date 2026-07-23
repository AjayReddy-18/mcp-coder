package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// testCommandMarkers maps a project marker file to the test command to run
// when it's present at the repository root, checked in order.
var testCommandMarkers = []struct {
	marker  string
	command string
}{
	{"go.mod", "go test ./..."},
	{"package.json", "npm test"},
	{"pyproject.toml", "pytest"},
	{"requirements.txt", "pytest"},
	{"Makefile", "make test"},
}

// RunTestsTool runs a sandboxed repository's test suite, auto-detecting the
// command from common project marker files unless one is given explicitly.
type RunTestsTool struct {
	repoRoot       string
	timeout        time.Duration
	maxOutputBytes int
}

// NewRunTestsTool returns a run_tests tool scoped to repoRoot.
func NewRunTestsTool(repoRoot string, timeout time.Duration, maxOutputBytes int) *RunTestsTool {
	return &RunTestsTool{repoRoot: repoRoot, timeout: timeout, maxOutputBytes: maxOutputBytes}
}

func (t *RunTestsTool) Name() string { return "run_tests" }

func (t *RunTestsTool) Description() string {
	return "Run the repository's test suite. Auto-detects the command from common project " +
		"files (go.mod, package.json, pyproject.toml, requirements.txt, Makefile); pass an " +
		"explicit command to override detection."
}

func (t *RunTestsTool) Parameters() ParamSchema {
	return ObjectSchema(nil, map[string]PropertySchema{
		"command": {Type: "string", Description: "Explicit test command to run, overriding auto-detection"},
	})
}

func (t *RunTestsTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	command := optionalString(args, "command", "")
	if command == "" {
		detected, err := detectTestCommand(t.repoRoot)
		if err != nil {
			return Result{Content: err.Error(), IsError: true}, nil
		}
		command = detected
	}

	output, exitCode, err := runCommand(ctx, t.repoRoot, t.timeout, "/bin/sh", "-c", command)
	if err != nil {
		return Result{}, err
	}

	result := truncate(output, t.maxOutputBytes)
	if exitCode != 0 {
		return Result{Content: fmt.Sprintf("command: %s\nexit code %d\n%s", command, exitCode, result), IsError: true}, nil
	}
	return Result{Content: fmt.Sprintf("command: %s\n%s", command, result)}, nil
}

// detectTestCommand infers a test command from marker files at repoRoot.
func detectTestCommand(repoRoot string) (string, error) {
	for _, m := range testCommandMarkers {
		if _, err := os.Stat(filepath.Join(repoRoot, m.marker)); err == nil {
			return m.command, nil
		}
	}
	return "", fmt.Errorf("could not auto-detect a test command for this repository; " +
		"call run_tests with an explicit \"command\" argument")
}
