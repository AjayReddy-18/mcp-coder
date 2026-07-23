package tools

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// maxSearchMatches bounds how many matches search_files collects before
// stopping, independent of byte-level truncation - this keeps the walk
// itself bounded on a repository with a very common pattern.
const maxSearchMatches = 500

var errMatchLimitReached = errors.New("tools: search match limit reached")

// SearchFilesTool searches file contents within a sandboxed repository for
// a regular expression, similar to grep -rn.
type SearchFilesTool struct {
	repoRoot       string
	maxOutputBytes int
}

// NewSearchFilesTool returns a search_files tool scoped to repoRoot.
func NewSearchFilesTool(repoRoot string, maxOutputBytes int) *SearchFilesTool {
	return &SearchFilesTool{repoRoot: repoRoot, maxOutputBytes: maxOutputBytes}
}

func (t *SearchFilesTool) Name() string { return "search_files" }

func (t *SearchFilesTool) Description() string {
	return "Search file contents within the repository for a regular expression, like grep -rn. " +
		"Returns matches as path:line:content. Skips .git."
}

func (t *SearchFilesTool) Parameters() ParamSchema {
	return ObjectSchema([]string{"pattern"}, map[string]PropertySchema{
		"pattern": {Type: "string", Description: "RE2 regular expression to search for"},
		"path":    {Type: "string", Description: "Directory to search, relative to the repository root (default '.')"},
	})
}

func (t *SearchFilesTool) Execute(ctx context.Context, args map[string]any) (Result, error) {
	pattern, err := requiredString(args, "pattern")
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}
	path := optionalString(args, "path", ".")

	re, err := regexp.Compile(pattern)
	if err != nil {
		return Result{Content: fmt.Sprintf("invalid regular expression %q: %v", pattern, err), IsError: true}, nil
	}

	searchRoot, err := ResolvePath(t.repoRoot, path)
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}
	absRepoRoot, err := filepath.Abs(t.repoRoot)
	if err != nil {
		return Result{Content: err.Error(), IsError: true}, nil
	}

	var matches []string
	walkErr := filepath.WalkDir(searchRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries rather than aborting the whole search
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}

		found, err := grepFile(p, re, maxSearchMatches-len(matches))
		if err != nil {
			return nil // unreadable/binary-ish file; skip it, don't fail the search
		}

		relPath, err := filepath.Rel(absRepoRoot, p)
		if err != nil {
			relPath = p
		}
		for _, m := range found {
			matches = append(matches, fmt.Sprintf("%s:%s", relPath, m))
		}
		if len(matches) >= maxSearchMatches {
			return errMatchLimitReached
		}
		return nil
	})
	if walkErr != nil && !errors.Is(walkErr, errMatchLimitReached) && ctx.Err() == nil {
		return Result{Content: fmt.Sprintf("search failed: %v", walkErr), IsError: true}, nil
	}
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}

	if len(matches) == 0 {
		return Result{Content: "no matches found"}, nil
	}

	content := strings.Join(matches, "\n")
	if len(matches) >= maxSearchMatches {
		content += fmt.Sprintf("\n... [stopped after %d matches]", maxSearchMatches)
	}
	return Result{Content: truncate(content, t.maxOutputBytes)}, nil
}

// grepFile scans a single file line by line, returning up to limit matches
// formatted as "<lineNum>:<line>".
func grepFile(path string, re *regexp.Regexp, limit int) ([]string, error) {
	if limit <= 0 {
		return nil, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var out []string
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if re.MatchString(line) {
			out = append(out, fmt.Sprintf("%d:%s", lineNum, line))
			if len(out) >= limit {
				break
			}
		}
	}
	// A scan error (e.g. a line too long, likely a binary file) just ends
	// this file's matches early rather than failing the whole search.
	return out, nil
}
