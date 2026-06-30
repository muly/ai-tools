package snippet_test

import (
	"strings"
	"testing"

	"github.com/rnk/ai-tools/internal/snippet"
)

func TestBuildAroundLineTruncatesLongText(t *testing.T) {
	t.Parallel()

	line := strings.Repeat("a", 400)
	text, _, _ := snippet.BuildAroundLine([]string{line}, 0, snippet.DefaultMaxLength)
	if len(text) != snippet.DefaultMaxLength {
		t.Fatalf("len(text) = %d, want %d", len(text), snippet.DefaultMaxLength)
	}
}

func TestBuildAroundLineReturnsLineBounds(t *testing.T) {
	t.Parallel()

	lines := []string{"one", "two", "three"}
	_, start, end := snippet.BuildAroundLine(lines, 1, snippet.DefaultMaxLength)
	if start != 1 || end != 3 {
		t.Fatalf("bounds = (%d, %d), want (1, 3)", start, end)
	}
}
