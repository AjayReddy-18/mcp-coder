package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// WriteFileTool creates or overwrites a file within a sandboxed repository,
// creating any missing parent directories.
type WriteFileTool struct {
	repoRoot string
}

// NewWriteFileTool returns a write_file tool scoped to repoRoot.
func NewWriteFileTool(repoRoot string) *WriteFileTool {
	return &WriteFileTool{repoRoot: repoRoot}
}

func (t *WriteFileTool) Name() string { return "write_file" }

func (t *WriteFileTool) Description() string {
	return "Create or overwrite a file in the repository, creating parent directories as " +
		"needed. Paths are relative to the repository root."
}

func (t *WriteFileTool) Parameters() ParamSchema {
	return ObjectSchema([]string{"path", "content"}, map[string]PropertySchema{
		"path":    {Type: "string", Description: "File path relative to the repository root"},
		"content": {Type: "string", Description: "Full content to write to the file"},
	})
}

func (t *WriteFileTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	path, err := requiredString(args, "path")
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}
	content := optionalString(args, "content", "")

	resolved, err := ResolvePath(t.repoRoot, path)
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}

	if err := os.MkdirAll(filepath.Dir(resolved), 0o755); err != nil {
		return Result{Content: fmt.Sprintf("cannot create parent directories for %q: %v", path, err), IsError: true}, nil
	}
	if err := os.WriteFile(resolved, []byte(content), 0o644); err != nil {
		return Result{Content: fmt.Sprintf("cannot write %q: %v", path, err), IsError: true}, nil
	}

	return Result{Content: fmt.Sprintf("wrote %d bytes to %s", len(content), path)}, nil
}
