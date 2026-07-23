package tools

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// ReadFileTool reads a file's contents from within a sandboxed repository.
type ReadFileTool struct {
	repoRoot       string
	maxOutputBytes int
}

// NewReadFileTool returns a read_file tool scoped to repoRoot. maxOutputBytes
// caps how much content is returned in a single call, protecting the LLM's
// context window from oversized files.
func NewReadFileTool(repoRoot string, maxOutputBytes int) *ReadFileTool {
	return &ReadFileTool{repoRoot: repoRoot, maxOutputBytes: maxOutputBytes}
}

func (t *ReadFileTool) Name() string { return "read_file" }

func (t *ReadFileTool) Description() string {
	return "Read a file's contents from the repository. Supports optional line-based " +
		"offset/limit for large files. Paths are relative to the repository root."
}

func (t *ReadFileTool) Parameters() ParamSchema {
	return ObjectSchema([]string{"path"}, map[string]PropertySchema{
		"path":   {Type: "string", Description: "File path relative to the repository root"},
		"offset": {Type: "integer", Description: "0-based line number to start reading from (default 0)"},
		"limit":  {Type: "integer", Description: "Maximum number of lines to return (default: all remaining lines)"},
	})
}

func (t *ReadFileTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	path, err := requiredString(args, "path")
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}
	offset, err := optionalInt(args, "offset", 0)
	if err != nil || offset < 0 {
		return Result{Content: "argument \"offset\" must be a non-negative number", IsError: true}, nil
	}
	limit, err := optionalInt(args, "limit", -1)
	if err != nil {
		return Result{Content: "argument \"limit\" must be a number", IsError: true}, nil
	}

	resolved, err := ResolvePath(t.repoRoot, path)
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return Result{Content: fmt.Sprintf("cannot read %q: %v", path, err), IsError: true}, nil
	}
	if info.IsDir() {
		return Result{Content: fmt.Sprintf("%q is a directory, not a file", path), IsError: true}, nil
	}

	data, err := os.ReadFile(resolved)
	if err != nil {
		return Result{Content: fmt.Sprintf("cannot read %q: %v", path, err), IsError: true}, nil
	}

	content := string(data)
	if offset > 0 || limit >= 0 {
		content = sliceLines(content, offset, limit)
	}

	return Result{Content: truncate(content, t.maxOutputBytes)}, nil
}

// sliceLines returns lines [offset, offset+limit) from content. A negative
// limit means "no limit" (return everything from offset onward).
func sliceLines(content string, offset, limit int) string {
	lines := strings.Split(content, "\n")
	if offset >= len(lines) {
		return ""
	}
	end := len(lines)
	if limit >= 0 && offset+limit < end {
		end = offset + limit
	}
	return strings.Join(lines[offset:end], "\n")
}
