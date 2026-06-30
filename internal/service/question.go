package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/search"
)

const defaultSearchLimit = 1

// ErrEmptyQuestion is returned when the question is blank.
var ErrEmptyQuestion = errors.New("question must not be empty")

// ErrNoAnswer is returned when search finds no matching documents.
var ErrNoAnswer = errors.New("no answer found")

// Answer is the best-matching response for a question.
type Answer struct {
	question string
	snippet  string
	citation string
	title    string
	path     string
	score    float64
}

// Question returns the original question text.
func (a Answer) Question() string {
	return a.question
}

// Snippet returns the excerpt used to answer the question.
func (a Answer) Snippet() string {
	return a.snippet
}

// Citation returns the source citation for the answer.
func (a Answer) Citation() string {
	return a.citation
}

// Title returns the source document title.
func (a Answer) Title() string {
	return a.title
}

// Path returns the source document path.
func (a Answer) Path() string {
	return a.path
}

// Score returns the relevance score of the answer.
func (a Answer) Score() float64 {
	return a.score
}

// Text returns a formatted answer suitable for tool output.
func (a Answer) Text() string {
	return fmt.Sprintf("%s\n\nSource: %s", a.snippet, a.citation)
}

// QuestionService coordinates question answering via search.
type QuestionService struct {
	engine      search.SearchEngine
	searchLimit int
}

// NewQuestionService constructs a QuestionService with an injected search engine.
func NewQuestionService(engine search.SearchEngine, opts ...Option) *QuestionService {
	if engine == nil {
		panic("service: SearchEngine must not be nil")
	}

	svc := &QuestionService{
		engine:      engine,
		searchLimit: defaultSearchLimit,
	}
	for _, opt := range opts {
		opt(svc)
	}
	if svc.searchLimit <= 0 {
		svc.searchLimit = defaultSearchLimit
	}
	return svc
}

// Option configures QuestionService.
type Option func(*QuestionService)

// WithSearchLimit sets how many search hits the service requests from the engine.
func WithSearchLimit(limit int) Option {
	return func(s *QuestionService) {
		s.searchLimit = limit
	}
}

// Answer finds the best matching documentation excerpt for a question.
func (s *QuestionService) Answer(ctx context.Context, question string) (Answer, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return Answer{}, ErrEmptyQuestion
	}
	if err := ctx.Err(); err != nil {
		return Answer{}, err
	}

	results, err := s.engine.Search(ctx, question, s.searchLimit)
	if err != nil {
		return Answer{}, fmt.Errorf("search question: %w", err)
	}
	if len(results) == 0 {
		return Answer{}, ErrNoAnswer
	}

	best := results[0]
	return Answer{
		question: question,
		snippet:  best.Snippet(),
		citation: best.Citation(),
		title:    best.Title(),
		path:     best.Path(),
		score:    best.Score(),
	}, nil
}

// AnswerFromResults builds an answer from pre-ranked search results.
// It is used internally and exposed for testing result selection logic.
func AnswerFromResults(question string, results []document.SearchResult) (Answer, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return Answer{}, ErrEmptyQuestion
	}
	if len(results) == 0 {
		return Answer{}, ErrNoAnswer
	}

	best := results[0]
	return Answer{
		question: question,
		snippet:  best.Snippet(),
		citation: best.Citation(),
		title:    best.Title(),
		path:     best.Path(),
		score:    best.Score(),
	}, nil
}
