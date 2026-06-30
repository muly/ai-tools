package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/service"
)

type stubEngine struct {
	results []document.SearchResult
	err     error
	lastQuery string
	lastLimit int
}

func (s *stubEngine) Search(ctx context.Context, query string, limit int) ([]document.SearchResult, error) {
	s.lastQuery = query
	s.lastLimit = limit
	if s.err != nil {
		return nil, s.err
	}
	return s.results, nil
}

func mustSearchResult(t *testing.T, path, title, snippet string, score float64) document.SearchResult {
	t.Helper()

	doc, err := document.New(path, snippet)
	if err != nil {
		t.Fatalf("document.New() error = %v", err)
	}

	match, err := document.NewMatchLocation(1, 1)
	if err != nil {
		t.Fatalf("NewMatchLocation() error = %v", err)
	}

	result, err := document.NewSearchResult(doc.ID(), doc.Source(), title, score, snippet, match)
	if err != nil {
		t.Fatalf("NewSearchResult() error = %v", err)
	}
	return result
}

func TestQuestionServiceReturnsBestAnswer(t *testing.T) {
	t.Parallel()

	engine := &stubEngine{
		results: []document.SearchResult{
			mustSearchResult(t, "/tmp/best.md", "Best", "best answer snippet", 200),
			mustSearchResult(t, "/tmp/other.md", "Other", "other snippet", 50),
		},
	}

	svc := service.NewQuestionService(engine)
	got, err := svc.Answer(context.Background(), "how do I deploy?")
	if err != nil {
		t.Fatalf("Answer() error = %v", err)
	}

	if got.Snippet() != "best answer snippet" {
		t.Fatalf("Snippet() = %q", got.Snippet())
	}
	if got.Title() != "Best" {
		t.Fatalf("Title() = %q", got.Title())
	}
	if got.Score() != 200 {
		t.Fatalf("Score() = %v, want 200", got.Score())
	}
	if !strings.Contains(got.Text(), "Source:") {
		t.Fatalf("Text() = %q", got.Text())
	}
	if engine.lastQuery != "how do I deploy?" {
		t.Fatalf("search query = %q", engine.lastQuery)
	}
	if engine.lastLimit != 1 {
		t.Fatalf("search limit = %d, want 1", engine.lastLimit)
	}
}

func TestQuestionServiceRejectsEmptyQuestion(t *testing.T) {
	t.Parallel()

	svc := service.NewQuestionService(&stubEngine{})
	_, err := svc.Answer(context.Background(), "  ")
	if !errors.Is(err, service.ErrEmptyQuestion) {
		t.Fatalf("error = %v, want ErrEmptyQuestion", err)
	}
}

func TestQuestionServiceReturnsNoAnswerWhenSearchIsEmpty(t *testing.T) {
	t.Parallel()

	svc := service.NewQuestionService(&stubEngine{results: nil})
	_, err := svc.Answer(context.Background(), "anything")
	if !errors.Is(err, service.ErrNoAnswer) {
		t.Fatalf("error = %v, want ErrNoAnswer", err)
	}
}

func TestQuestionServicePropagatesSearchError(t *testing.T) {
	t.Parallel()

	engine := &stubEngine{err: errors.New("search failed")}
	svc := service.NewQuestionService(engine)

	_, err := svc.Answer(context.Background(), "question")
	if err == nil {
		t.Fatal("Answer() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "search failed") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestQuestionServiceRespectsContextCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	svc := service.NewQuestionService(&stubEngine{})
	_, err := svc.Answer(ctx, "question")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestQuestionServiceWithSearchLimit(t *testing.T) {
	t.Parallel()

	engine := &stubEngine{
		results: []document.SearchResult{
			mustSearchResult(t, "/tmp/a.md", "A", "snippet", 10),
		},
	}

	svc := service.NewQuestionService(engine, service.WithSearchLimit(3))
	_, err := svc.Answer(context.Background(), "question")
	if err != nil {
		t.Fatalf("Answer() error = %v", err)
	}
	if engine.lastLimit != 3 {
		t.Fatalf("search limit = %d, want 3", engine.lastLimit)
	}
}

func TestAnswerFromResultsSelectsFirstResult(t *testing.T) {
	t.Parallel()

	results := []document.SearchResult{
		mustSearchResult(t, "/tmp/top.md", "Top", "top snippet", 99),
		mustSearchResult(t, "/tmp/low.md", "Low", "low snippet", 1),
	}

	got, err := service.AnswerFromResults("what is go?", results)
	if err != nil {
		t.Fatalf("AnswerFromResults() error = %v", err)
	}
	if got.Snippet() != "top snippet" {
		t.Fatalf("Snippet() = %q", got.Snippet())
	}
	if got.Question() != "what is go?" {
		t.Fatalf("Question() = %q", got.Question())
	}
}

func TestNewPanicsOnNilEngine(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for nil engine")
		}
	}()

	service.NewQuestionService(nil)
}
