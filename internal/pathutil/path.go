// Package pathutil provides shared filesystem path normalization.
package pathutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func expandHome(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

// Clean expands a home directory prefix and returns a cleaned path.
func Clean(path string) (string, error) {
	if path == "" {
		return "", errors.New("path is empty")
	}

	expanded, err := expandHome(path)
	if err != nil {
		return "", err
	}

	return filepath.Clean(expanded), nil
}

// Absolute trims whitespace, expands a home directory prefix, and resolves an absolute path.
func Absolute(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errors.New("path is empty")
	}

	expanded, err := expandHome(path)
	if err != nil {
		return "", err
	}

	abs, err := filepath.Abs(filepath.Clean(expanded))
	if err != nil {
		return "", fmt.Errorf("resolve absolute path: %w", err)
	}

	return abs, nil
}
