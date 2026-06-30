package search_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/index"
	"github.com/rnk/ai-tools/internal/search"
)

type sliceCorpus struct {
	docs []document.Document
}

func (c sliceCorpus) Documents() []document.Document {
	return c.docs
}

func mustDocument(t *testing.T, path, content string) document.Document {
	t.Helper()

	doc, err := document.New(path, content)
	if err != nil {
		t.Fatalf("document.New() error = %v", err)
	}
	return doc
}

func TestKeywordSearchExactPhraseRanksHighest(t *testing.T) {
	t.Parallel()

	phraseDoc := mustDocument(t, "/tmp/phrase.md", "# Doc\n\nuse error handling in code\n")
	wordDoc := mustDocument(t, "/tmp/words.md", "# Doc\n\nerror and handling separately\n")

	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{wordDoc, phraseDoc}})
	results, err := engine.Search(context.Background(), "error handling", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	if results[0].Path() != phraseDoc.Path() {
		t.Fatalf("top path = %q, want %q", results[0].Path(), phraseDoc.Path())
	}
	if results[0].Score() < float64(search.ScoreExactPhrase) {
		t.Fatalf("top score = %v, want at least %d", results[0].Score(), search.ScoreExactPhrase)
	}
}

func TestKeywordSearchExactKeywordScore(t *testing.T) {
	t.Parallel()

	doc := mustDocument(t, "/tmp/exact.md", "# Doc\n\nan error occurred\n")
	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{doc}})

	results, err := engine.Search(context.Background(), "error", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}

	want := float64(search.ScoreExactKeyword + search.ScoreOccurrence)
	if results[0].Score() != want {
		t.Fatalf("Score() = %v, want %v", results[0].Score(), want)
	}
}

func TestKeywordSearchPartialMatchScore(t *testing.T) {
	t.Parallel()

	doc := mustDocument(t, "/tmp/partial.md", "# Doc\n\nauthentication flow\n")
	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{doc}})

	results, err := engine.Search(context.Background(), "auth", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}

	want := float64(search.ScorePartialMatch + search.ScoreOccurrence)
	if results[0].Score() != want {
		t.Fatalf("Score() = %v, want %v", results[0].Score(), want)
	}
}

func TestKeywordSearchOccurrenceAddsPerMatch(t *testing.T) {
	t.Parallel()

	doc := mustDocument(t, "/tmp/many.md", "# Doc\n\nerror one\nerror two\n")
	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{doc}})

	results, err := engine.Search(context.Background(), "error", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	perMatch := float64(search.ScoreExactKeyword + search.ScoreOccurrence)
	want := perMatch * 2
	if results[0].Score() != want {
		t.Fatalf("Score() = %v, want %v", results[0].Score(), want)
	}
}

func TestKeywordSearchReturnsSortedResults(t *testing.T) {
	t.Parallel()

	low := mustDocument(t, "/tmp/low.md", "# Doc\n\nerror only\n")
	high := mustDocument(t, "/tmp/high.md", "# Doc\n\nerror handling guide\n")

	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{low, high}})
	results, err := engine.Search(context.Background(), "error handling", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	if results[0].Score() <= results[1].Score() {
		t.Fatalf("scores not descending: %v <= %v", results[0].Score(), results[1].Score())
	}
}

func TestKeywordSearchRespectsLimit(t *testing.T) {
	t.Parallel()

	docs := make([]document.Document, 0, 4)
	for i := 0; i < 4; i++ {
		docs = append(docs, mustDocument(t, "/tmp/limit.md", "# Doc\n\nshared keyword\n"))
	}

	engine := search.NewKeywordSearch(sliceCorpus{docs: docs})
	results, err := engine.Search(context.Background(), "keyword", 2)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
}

func TestKeywordSearchEmptyQueryReturnsNoResults(t *testing.T) {
	t.Parallel()

	doc := mustDocument(t, "/tmp/doc.md", "# Doc\n\ncontent\n")
	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{doc}})

	results, err := engine.Search(context.Background(), "  ", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if results != nil {
		t.Fatalf("results = %#v, want nil", results)
	}
}

func TestKeywordSearchWithIndexCorpus(t *testing.T) {
	t.Parallel()

	idx := index.NewMemoryIndex()
	doc := mustDocument(t, "/tmp/indexed.md", "# Indexed\n\nmemory index corpus\n")
	if err := idx.Add(doc); err != nil {
		t.Fatal(err)
	}

	engine := search.NewKeywordSearch(search.IndexCorpus{Index: idx})
	results, err := engine.Search(context.Background(), "memory", 5)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	if !strings.Contains(results[0].Snippet(), "memory") {
		t.Fatalf("Snippet() = %q", results[0].Snippet())
	}
}

func TestKeywordSearchRespectsContextCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{
		mustDocument(t, "/tmp/doc.md", "# Doc\n\ncontent\n"),
	}})

	_, err := engine.Search(ctx, "content", 10)
	if err == nil {
		t.Fatal("Search() error = nil, want error")
	}
}

func TestNewKeywordSearchPanicsOnNilCorpus(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for nil corpus")
		}
	}()

	search.NewKeywordSearch(nil)
}

func TestSearchEngineInterface(t *testing.T) {
	t.Parallel()

	var engine search.SearchEngine = search.NewKeywordSearch(sliceCorpus{})
	if engine == nil {
		t.Fatal("engine is nil")
	}
}

func TestKeywordSearchIgnoresTrailingPunctuation(t *testing.T) {
	t.Parallel()

	urlDoc := mustDocument(t, "/tmp/urls.md", "dev url: dev.google.com\n")
	timeoutDoc := mustDocument(t, "/tmp/config.md", "dev timeout: 60sec\n")
	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{urlDoc, timeoutDoc}})

	results, err := engine.Search(context.Background(), "What is dev timeout?", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) == 0 {
		t.Fatal("len(results) = 0, want matches")
	}
	if results[0].Path() != timeoutDoc.Path() {
		t.Fatalf("top path = %q, want %q", results[0].Path(), timeoutDoc.Path())
	}
	if !strings.Contains(results[0].Snippet(), "60sec") {
		t.Fatalf("snippet = %q, want 60sec", results[0].Snippet())
	}
}

func TestKeywordSearchPhrasePlusKeywordScoring(t *testing.T) {
	t.Parallel()

	doc := mustDocument(t, "/tmp/combo.md", "# Doc\n\nerror handling for error cases\n")
	engine := search.NewKeywordSearch(sliceCorpus{docs: []document.Document{doc}})

	results, err := engine.Search(context.Background(), "error handling", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	// phrase(100) + "error" twice(110) + "handling" once(55)
	want := float64(search.ScoreExactPhrase + 3*(search.ScoreExactKeyword+search.ScoreOccurrence))
	if math.Abs(results[0].Score()-want) > 0.001 {
		t.Fatalf("Score() = %v, want %v", results[0].Score(), want)
	}
}
