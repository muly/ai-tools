package document_test

import (
	"strings"
	"testing"

	"github.com/rnk/ai-tools/internal/document"
)

func TestNewSearchResult(t *testing.T) {
	t.Parallel()

	id, err := document.NewID("/tmp/guide.md")
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	source, err := document.NewSource("/tmp/guide.md", "")
	if err != nil {
		t.Fatalf("NewSource() error = %v", err)
	}
	match, err := document.NewMatchLocation(4, 6)
	if err != nil {
		t.Fatalf("NewMatchLocation() error = %v", err)
	}

	result, err := document.NewSearchResult(id, source, "Guide", 0.92, "matched text", match)
	if err != nil {
		t.Fatalf("NewSearchResult() error = %v", err)
	}

	if result.DocumentID() != id {
		t.Fatalf("DocumentID() = %q", result.DocumentID())
	}
	if result.Score() != 0.92 {
		t.Fatalf("Score() = %v", result.Score())
	}
	if result.Snippet() != "matched text" {
		t.Fatalf("Snippet() = %q", result.Snippet())
	}
	if result.Citation() != result.Path() {
		t.Fatalf("Citation() = %q, want path only", result.Citation())
	}
	if result.HasSection() {
		t.Fatal("HasSection() = true, want false")
	}
}

func TestNewSearchResultWithSection(t *testing.T) {
	t.Parallel()

	id, err := document.NewID("/tmp/guide.md")
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	source, err := document.NewSource("/tmp/guide.md", "")
	if err != nil {
		t.Fatalf("NewSource() error = %v", err)
	}
	match, err := document.NewMatchLocation(4, 6)
	if err != nil {
		t.Fatalf("NewMatchLocation() error = %v", err)
	}
	section, err := document.NewSection(2, "setup", "Setup", 3, 10)
	if err != nil {
		t.Fatalf("NewSection() error = %v", err)
	}

	result, err := document.NewSearchResultWithSection(id, source, "Guide", 1.0, "snippet", match, section)
	if err != nil {
		t.Fatalf("NewSearchResultWithSection() error = %v", err)
	}

	if !result.HasSection() {
		t.Fatal("HasSection() = false, want true")
	}
	heading, ok := result.SectionHeading()
	if !ok || heading != "Setup" {
		t.Fatalf("SectionHeading() = (%q, %v)", heading, ok)
	}
	if !strings.Contains(result.Citation(), "> Setup") {
		t.Fatalf("Citation() = %q", result.Citation())
	}
}

func TestNewSearchResultValidation(t *testing.T) {
	t.Parallel()

	id, _ := document.NewID("/tmp/a.md")
	source, _ := document.NewSource("/tmp/a.md", "")
	match, _ := document.NewMatchLocation(1, 2)

	tests := []struct {
		name string
		run  func() error
		want string
	}{
		{
			name: "empty id",
			run: func() error {
				_, err := document.NewSearchResult("", source, "T", 1, "s", match)
				return err
			},
			want: "document id",
		},
		{
			name: "negative score",
			run: func() error {
				_, err := document.NewSearchResult(id, source, "T", -0.1, "s", match)
				return err
			},
			want: "score",
		},
		{
			name: "empty snippet",
			run: func() error {
				_, err := document.NewSearchResult(id, source, "T", 1, "  ", match)
				return err
			},
			want: "snippet",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.run()
			if err == nil {
				t.Fatal("error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tt.want)
			}
		})
	}
}
