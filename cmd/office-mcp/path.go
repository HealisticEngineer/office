package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// maxOutputPathLen is a sane upper bound on how long a requested output
// path may be, to reject pathological input early.
const maxOutputPathLen = 4096

// resolveOutputPath validates requestedPath and resolves it against baseDir,
// rejecting any path that would escape baseDir (directory traversal). A
// relative requestedPath is joined to baseDir; an absolute requestedPath
// must itself resolve to a location inside baseDir.
func resolveOutputPath(baseDir, requestedPath string) (string, error) {
	if requestedPath == "" {
		return "", errors.New("path is required")
	}
	if len(requestedPath) > maxOutputPathLen {
		return "", fmt.Errorf("path exceeds maximum length of %d characters", maxOutputPathLen)
	}
	if strings.ContainsRune(requestedPath, 0) {
		return "", errors.New("path contains an invalid character")
	}

	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", fmt.Errorf("resolving base output directory: %w", err)
	}

	var candidate string
	if filepath.IsAbs(requestedPath) {
		candidate = filepath.Clean(requestedPath)
	} else {
		candidate = filepath.Join(absBase, requestedPath)
	}

	rel, err := filepath.Rel(absBase, candidate)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes the allowed output directory %q", requestedPath, absBase)
	}

	if err := os.MkdirAll(filepath.Dir(candidate), 0o755); err != nil {
		return "", fmt.Errorf("creating output directory: %w", err)
	}

	return candidate, nil
}
