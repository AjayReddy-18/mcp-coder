package tools

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ListDirectoryTool lists the immediate contents of a directory within a
// sandboxed repository.
type ListDirectoryTool struct {
	repoRoot string
}

// NewListDirectoryTool returns a list_directory tool scoped to repoRoot.
func NewListDirectoryTool(repoRoot string) *ListDirectoryTool {
	return &ListDirectoryTool{repoRoot: repoRoot}
}

func (t *ListDirectoryTool) Name() string { return "list_directory" }

func (t *ListDirectoryTool) Description() string {
	return "List the immediate contents (files and subdirectories) of a directory in the " +
		"repository. Not recursive. Paths are relative to the repository root."
}

func (t *ListDirectoryTool) Parameters() ParamSchema {
	return ObjectSchema([]string{"path"}, map[string]PropertySchema{
		"path": {Type: "string", Description: "Directory path relative to the repository root ('.' for the root)"},
	})
}

func (t *ListDirectoryTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	path, err := requiredString(args, "path")
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}

	resolved, err := ResolvePath(t.repoRoot, path)
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}

	entries, err := os.ReadDir(resolved)
	if err != nil {
		return Result{Content: fmt.Sprintf("cannot list %q: %v", path, err), IsError: true}, nil
	}

	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	sort.Strings(names)

	byName := make(map[string]os.DirEntry, len(entries))
	for _, e := range entries {
		byName[e.Name()] = e
	}

	var b strings.Builder
	for _, name := range names {
		e := byName[name]
		if e.IsDir() {
			fmt.Fprintf(&b, "%s/\n", name)
			continue
		}
		info, statErr := e.Info()
		if statErr != nil {
			fmt.Fprintf(&b, "%s\n", name)
			continue
		}
		fmt.Fprintf(&b, "%s\t%d bytes\n", name, info.Size())
	}

	if b.Len() == 0 {
		return Result{Content: "(empty directory)"}, nil
	}
	return Result{Content: b.String()}, nil
}
