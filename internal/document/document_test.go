package document_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/rnk/ai-tools/internal/document"
)

func TestNewDocument(t *testing.T) {
	t.Parallel()

	doc, err := document.New("/tmp/guide.md", "# Guide\n\nBody\n")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if doc.ID() == "" {
		t.Fatal("ID() is empty")
	}
	if doc.Path() == "" {
		t.Fatal("Path() is empty")
	}
	if doc.Content() != "# Guide\n\nBody\n" {
		t.Fatalf("Content() = %q", doc.Content())
	}
	if doc.Title() != "guide" {
		t.Fatalf("Title() = %q, want guide", doc.Title())
	}
	if doc.LineCount() != 4 {
		t.Fatalf("LineCount() = %d, want 4", doc.LineCount())
	}
	if doc.ByteLen() != len("# Guide\n\nBody\n") {
		t.Fatalf("ByteLen() = %d", doc.ByteLen())
	}
	if doc.URI()[:6] != "doc://" {
		t.Fatalf("URI() = %q, want doc:// prefix", doc.URI())
	}
}

func TestNewIDIsDeterministic(t *testing.T) {
	t.Parallel()

	id1, err := document.NewID("/tmp/same.md")
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}

	id2, err := document.NewID("/tmp/same.md")
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}

	if id1 != id2 {
		t.Fatalf("IDs differ: %q vs %q", id1, id2)
	}
}

func TestNewRejectsEmptyPath(t *testing.T) {
	t.Parallel()

	_, err := document.New("  ", "content")
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func TestNewWithMetadataUsesTitle(t *testing.T) {
	t.Parallel()

	meta := document.NewMetadata("Custom Title", "desc", []string{"go"})
	doc, err := document.NewWithMetadata("/tmp/x.md", "body", meta)
	if err != nil {
		t.Fatalf("NewWithMetadata() error = %v", err)
	}

	if doc.Title() != "Custom Title" {
		t.Fatalf("Title() = %q, want Custom Title", doc.Title())
	}
	if !doc.Metadata().HasTag("go") {
		t.Fatal("expected go tag")
	}
}

func TestWithSectionsIsImmutable(t *testing.T) {
	t.Parallel()

	doc, err := document.New("/tmp/doc.md", "content")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	section, err := document.NewSection(2, "intro", "Intro", 1, 5)
	if err != nil {
		t.Fatalf("NewSection() error = %v", err)
	}

	updated := doc.WithSections([]document.Section{section})
	if updated.SectionCount() != 1 {
		t.Fatalf("updated SectionCount() = %d, want 1", updated.SectionCount())
	}
	if doc.SectionCount() != 0 {
		t.Fatal("original document was mutated")
	}
}

func TestSectionByAnchorAndContainingLine(t *testing.T) {
	t.Parallel()

	sections := mustSections(t,
		sectionSpec{2, "intro", "Intro", 1, 10},
		sectionSpec{3, "setup", "Setup", 5, 10},
	)

	doc, err := document.New("/tmp/doc.md", stringsRepeat("line\n", 10))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	doc = doc.WithSections(sections)

	got, ok := doc.SectionByAnchor("setup")
	if !ok {
		t.Fatal("SectionByAnchor() not found")
	}
	if got.Heading() != "Setup" {
		t.Fatalf("heading = %q", got.Heading())
	}

	contain, ok := doc.SectionContainingLine(7)
	if !ok {
		t.Fatal("SectionContainingLine() not found")
	}
	if contain.Anchor() != "setup" {
		t.Fatalf("anchor = %q, want setup", contain.Anchor())
	}
}

func TestWithModified(t *testing.T) {
	t.Parallel()

	doc, err := document.New("/tmp/doc.md", "x")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ts := time.Date(2026, 6, 26, 12, 0, 0, 0, time.UTC)
	updated := doc.WithModified(ts)

	got, ok := updated.Modified()
	if !ok {
		t.Fatal("Modified() ok = false, want true")
	}
	if !got.Equal(ts) {
		t.Fatalf("Modified() = %v, want %v", got, ts)
	}

	_, ok = doc.Modified()
	if ok {
		t.Fatal("original document has modified time")
	}
}

func TestCustomURI(t *testing.T) {
	t.Parallel()

	doc, err := document.NewWithURI("/tmp/custom.md", "body", "doc://custom")
	if err != nil {
		t.Fatalf("NewWithURI() error = %v", err)
	}

	if doc.URI() != "doc://custom" {
		t.Fatalf("URI() = %q, want doc://custom", doc.URI())
	}
	if doc.Source().ConfiguredURI() != "doc://custom" {
		t.Fatalf("ConfiguredURI() = %q", doc.Source().ConfiguredURI())
	}
}

func TestPathNormalizationUsesAbsolutePath(t *testing.T) {
	t.Parallel()

	rel := "doc.md"
	abs, err := filepath.Abs(rel)
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}

	doc, err := document.New(rel, "x")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if doc.Path() != abs {
		t.Fatalf("Path() = %q, want %q", doc.Path(), abs)
	}
}

type sectionSpec struct {
	level               int
	anchor, heading     string
	startLine, endLine  int
}

func mustSections(t *testing.T, specs ...sectionSpec) []document.Section {
	t.Helper()

	sections := make([]document.Section, 0, len(specs))
	for _, spec := range specs {
		section, err := document.NewSection(spec.level, spec.anchor, spec.heading, spec.startLine, spec.endLine)
		if err != nil {
			t.Fatalf("NewSection() error = %v", err)
		}
		sections = append(sections, section)
	}
	return sections
}

func stringsRepeat(s string, n int) string {
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}
