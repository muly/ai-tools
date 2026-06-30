package index_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/index"
)

func mustDocument(t *testing.T, path, content string) document.Document {
	t.Helper()

	doc, err := document.New(path, content)
	if err != nil {
		t.Fatalf("document.New() error = %v", err)
	}
	return doc
}

func mustDocumentWithSections(t *testing.T, path, content string, sections []document.Section) document.Document {
	t.Helper()

	doc := mustDocument(t, path, content)
	return doc.WithSections(sections)
}

func mustSection(t *testing.T, level int, anchor, heading string, start, end int) document.Section {
	t.Helper()

	section, err := document.NewSection(level, anchor, heading, start, end)
	if err != nil {
		t.Fatalf("NewSection() error = %v", err)
	}
	return section
}

func TestMemoryIndexAddAndSearch(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	doc := mustDocument(t, "/tmp/go.md", "# Go Guide\n\nGo is great for servers.\n")

	if err := idx.Add(doc); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if idx.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", idx.Len())
	}

	results, err := idx.Search("servers", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	if !strings.Contains(results[0].Snippet(), "servers") {
		t.Fatalf("Snippet() = %q", results[0].Snippet())
	}
}

func TestMemoryIndexPrefersTitleMatches(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()

	alpha := mustDocument(t, "/tmp/alpha.md", "# Alpha\n\nmentions beta in body\n")
	beta := mustDocumentWithMetadata(t, "/tmp/beta.md", "# Other\n\nplain body\n", "Beta Overview", nil)

	if err := idx.Add(alpha); err != nil {
		t.Fatal(err)
	}
	if err := idx.Add(beta); err != nil {
		t.Fatal(err)
	}

	results, err := idx.Search("beta", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) < 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	if results[0].Path() != beta.Path() {
		t.Fatalf("top result path = %q, want %q", results[0].Path(), beta.Path())
	}
}

func mustDocumentWithMetadata(t *testing.T, path, content, title string, tags []string) document.Document {
	t.Helper()

	meta := document.NewMetadata(title, "", tags)
	doc, err := document.NewWithMetadata(path, content, meta)
	if err != nil {
		t.Fatalf("NewWithMetadata() error = %v", err)
	}
	return doc
}

func TestMemoryIndexRemove(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	doc := mustDocument(t, "/tmp/remove.md", "# Remove\n\nunique-token-xyz\n")

	if err := idx.Add(doc); err != nil {
		t.Fatal(err)
	}
	if !idx.Remove(doc.ID()) {
		t.Fatal("Remove() = false, want true")
	}
	if idx.Remove(doc.ID()) {
		t.Fatal("second Remove() = true, want false")
	}
	if idx.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", idx.Len())
	}

	results, err := idx.Search("unique-token-xyz", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Fatalf("len(results) = %d, want 0", len(results))
	}
}

func TestMemoryIndexReloadReplacesDocuments(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	oldDoc := mustDocument(t, "/tmp/old.md", "# Old\n\nqxzoldtoken\n")
	newDoc := mustDocument(t, "/tmp/new.md", "# New\n\nqabnewtoken\n")

	if err := idx.Add(oldDoc); err != nil {
		t.Fatal(err)
	}

	idx.Reload([]document.Document{newDoc})

	if idx.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", idx.Len())
	}

	oldResults, err := idx.Search("qxzoldtoken", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(oldResults) != 0 {
		t.Fatalf("old search len = %d, want 0", len(oldResults))
	}

	newResults, err := idx.Search("qabnewtoken", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(newResults) != 1 {
		t.Fatalf("new search len = %d, want 1", len(newResults))
	}
}

func TestMemoryIndexAddReplacesExistingDocument(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	path := "/tmp/replace.md"

	first := mustDocument(t, path, "# First\n\nalpha\n")
	second := mustDocument(t, path, "# Second\n\nbeta\n")

	if err := idx.Add(first); err != nil {
		t.Fatal(err)
	}
	if err := idx.Add(second); err != nil {
		t.Fatal(err)
	}
	if idx.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", idx.Len())
	}

	alphaResults, _ := idx.Search("alpha", 10)
	if len(alphaResults) != 0 {
		t.Fatalf("alpha results = %d, want 0", len(alphaResults))
	}

	betaResults, _ := idx.Search("beta", 10)
	if len(betaResults) != 1 {
		t.Fatalf("beta results = %d, want 1", len(betaResults))
	}
}

func TestMemoryIndexSearchRespectsLimit(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	for i := 0; i < 5; i++ {
		doc := mustDocument(t, fmt.Sprintf("/tmp/doc-%d.md", i), "# Shared\n\nshared keyword\n")
		if err := idx.Add(doc); err != nil {
			t.Fatal(err)
		}
	}

	results, err := idx.Search("shared keyword", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
}

func TestMemoryIndexSearchAttachesSection(t *testing.T) {
	t.Parallel()

	content := "# Guide\n\n## Setup\n\ninstall package\n"
	sections := []document.Section{
		mustSection(t, 2, "setup", "Setup", 3, 5),
	}
	doc := mustDocumentWithSections(t, "/tmp/guide.md", content, sections)

	idx := index.NewMemoryIndex()
	if err := idx.Add(doc); err != nil {
		t.Fatal(err)
	}

	results, err := idx.Search("install", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	if !results[0].HasSection() {
		t.Fatal("expected section on result")
	}
	heading, ok := results[0].SectionHeading()
	if !ok || heading != "Setup" {
		t.Fatalf("SectionHeading() = (%q, %v)", heading, ok)
	}
}

func TestMemoryIndexAddRejectsEmptyID(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	err := idx.Add(document.Document{})
	if err == nil {
		t.Fatal("Add() error = nil, want error")
	}
}

func TestMemoryIndexConcurrentAccess(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	doc := mustDocument(t, "/tmp/concurrent.md", "# Concurrent\n\nworker safe\n")

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = idx.Add(doc)
				_, _ = idx.Search("worker", 5)
				_, _ = idx.Get(doc.ID())
				_ = idx.Len()
			}
		}()
	}
	wg.Wait()
}

func TestMemoryIndexGet(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	doc := mustDocument(t, "/tmp/get.md", "# Get\n")
	if err := idx.Add(doc); err != nil {
		t.Fatal(err)
	}

	got, ok := idx.Get(doc.ID())
	if !ok {
		t.Fatal("Get() ok = false, want true")
	}
	if got.Content() != doc.Content() {
		t.Fatalf("Content() = %q", got.Content())
	}
}
