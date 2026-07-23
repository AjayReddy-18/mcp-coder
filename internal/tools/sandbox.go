package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolvePath resolves a user/LLM-supplied path against repoRoot and
// guarantees the result stays within repoRoot. This is the single
// containment check every filesystem and terminal tool must go through
// before touching the filesystem - it is what stops the agent from
// reading or writing outside the repository it was scoped to, whether via
// "../" traversal, an absolute path, or a symlink planted inside the repo
// that points outside it.
func ResolvePath(repoRoot, userPath string) (string, error) {
	if userPath == "" {
		return "", fmt.Errorf("sandbox: path must not be empty")
	}

	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return "", fmt.Errorf("sandbox: resolving repository root: %w", err)
	}
	// The root itself must exist and must not be a symlink to somewhere
	// else, so containment checks below compare against its real location.
	evalRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return "", fmt.Errorf("sandbox: repository root %q is not accessible: %w", repoRoot, err)
	}

	joined := filepath.Join(evalRoot, userPath)
	cleaned := filepath.Clean(joined)

	if err := checkContained(evalRoot, cleaned); err != nil {
		return "", err
	}

	// If the target (or the deepest existing ancestor of it) is itself a
	// symlink, resolve it and re-check containment - a symlink physically
	// inside the repo can still point outside it.
	resolved, err := resolveExistingSymlinks(cleaned)
	if err != nil {
		return "", fmt.Errorf("sandbox: resolving %q: %w", userPath, err)
	}
	if err := checkContained(evalRoot, resolved); err != nil {
		return "", err
	}

	return cleaned, nil
}

// checkContained returns an error unless target is evalRoot itself or a
// descendant of it.
func checkContained(evalRoot, target string) error {
	rel, err := filepath.Rel(evalRoot, target)
	if err != nil {
		return fmt.Errorf("sandbox: path escapes repository root: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("sandbox: path %q escapes repository root", target)
	}
	return nil
}

// resolveExistingSymlinks walks up from path until it finds an ancestor
// that exists, resolves symlinks on that ancestor, and rejoins the
// non-existent tail. This lets ResolvePath sandbox-check write targets
// that don't exist yet without failing on filepath.EvalSymlinks.
func resolveExistingSymlinks(path string) (string, error) {
	if _, err := os.Lstat(path); err == nil {
		return filepath.EvalSymlinks(path)
	}

	parent := filepath.Dir(path)
	if parent == path {
		// Reached the filesystem root without finding an existing ancestor.
		return path, nil
	}
	resolvedParent, err := resolveExistingSymlinks(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolvedParent, filepath.Base(path)), nil
}
