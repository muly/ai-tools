package pathutil_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rnk/ai-tools/internal/pathutil"
)

func TestCleanRejectsEmptyPath(t *testing.T) {
	t.Parallel()

	_, err := pathutil.Clean("")
	if err == nil {
		t.Fatal("Clean() error = nil, want error")
	}
}

func TestAbsoluteTrimsWhitespace(t *testing.T) {
	t.Parallel()

	abs, err := pathutil.Absolute("  " + string(filepath.Separator) + "tmp  ")
	if err != nil {
		t.Fatalf("Absolute() error = %v", err)
	}
	if strings.Contains(abs, "  ") {
		t.Fatalf("Absolute() = %q, want trimmed path", abs)
	}
}

func TestAbsoluteExpandsHome(t *testing.T) {
	t.Parallel()

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir() error = %v", err)
	}

	abs, err := pathutil.Absolute("~/notes.md")
	if err != nil {
		t.Fatalf("Absolute() error = %v", err)
	}

	want := filepath.Join(home, "notes.md")
	if abs != want {
		t.Fatalf("Absolute() = %q, want %q", abs, want)
	}
}
