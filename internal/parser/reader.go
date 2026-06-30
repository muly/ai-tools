package parser

import (
	"fmt"
	"os"
	"time"
)

// OSFileReader reads files from the local filesystem.
type OSFileReader struct{}

// NewOSFileReader returns a FileReader backed by the operating system.
func NewOSFileReader() OSFileReader {
	return OSFileReader{}
}

// Read loads file contents from disk.
func (OSFileReader) Read(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file %q: %w", path, err)
	}
	return data, nil
}

// ModTime returns the file modification timestamp.
func (OSFileReader) ModTime(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, fmt.Errorf("stat file %q: %w", path, err)
	}
	return info.ModTime(), nil
}
