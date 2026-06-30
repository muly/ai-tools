package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/search"
	"github.com/rnk/ai-tools/internal/service"
)

// Server exposes doc-serve-mcp tools over MCP.
type Server struct {
	mcp                *mcpsdk.Server
	questions          service.Answerer
	search             search.SearchEngine
	defaultSearchLimit int
}

// Option configures Server.
type Option func(*Server)

// WithDefaultSearchLimit sets the default result limit for search_docs.
func WithDefaultSearchLimit(limit int) Option {
	return func(s *Server) {
		s.defaultSearchLimit = limit
	}
}

// New constructs an MCP server with the given services.
// It registers the answer_question and search_docs tools.
func New(questions service.Answerer, engine search.SearchEngine, opts ...Option) (*Server, error) {
	if questions == nil {
		return nil, errors.New("question service must not be nil")
	}
	if engine == nil {
		return nil, errors.New("search engine must not be nil")
	}

	s := &Server{
		mcp: mcpsdk.NewServer(&mcpsdk.Implementation{
			Name:    ServerName,
			Version: ServerVersion,
		}, nil),
		questions:          questions,
		search:             engine,
		defaultSearchLimit: DefaultSearchLimit,
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.defaultSearchLimit <= 0 {
		s.defaultSearchLimit = DefaultSearchLimit
	}

	mcpsdk.AddTool(s.mcp, &mcpsdk.Tool{
		Name:        "answer_question",
		Description: "Answer a question using indexed markdown documentation.",
	}, s.answerQuestion)

	mcpsdk.AddTool(s.mcp, &mcpsdk.Tool{
		Name:        "search_docs",
		Description: "Search indexed markdown documentation and return ranked matches.",
	}, s.searchDocs)

	return s, nil
}

// Run serves MCP requests over stdio until the context is cancelled or the client disconnects.
func (s *Server) Run(ctx context.Context) error {
	return s.mcp.Run(ctx, &mcpsdk.StdioTransport{})
}

// MCPServer returns the underlying MCP server for advanced integration and tests.
func (s *Server) MCPServer() *mcpsdk.Server {
	return s.mcp
}

func (s *Server) answerQuestion(ctx context.Context, _ *mcpsdk.CallToolRequest, input AnswerQuestionInput) (*mcpsdk.CallToolResult, AnswerQuestionOutput, error) {
	answer, err := s.questions.Answer(ctx, input.Question)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmptyQuestion):
			return nil, AnswerQuestionOutput{}, fmt.Errorf("%s: %w", errCodeEmptyQuestion, err)
		case errors.Is(err, service.ErrNoAnswer):
			return nil, AnswerQuestionOutput{}, fmt.Errorf("%s: %w", errCodeNoAnswer, err)
		default:
			return nil, AnswerQuestionOutput{}, fmt.Errorf("%s: %w", errCodeInternal, err)
		}
	}

	return nil, AnswerQuestionOutput{
		Question: answer.Question(),
		Answer:   answer.Text(),
		Snippet:  answer.Snippet(),
		Citation: answer.Citation(),
		Title:    answer.Title(),
		Path:     answer.Path(),
		Score:    answer.Score(),
	}, nil
}

func (s *Server) searchDocs(ctx context.Context, _ *mcpsdk.CallToolRequest, input SearchDocsInput) (*mcpsdk.CallToolResult, SearchDocsOutput, error) {
	query := strings.TrimSpace(input.Query)
	if query == "" {
		return nil, SearchDocsOutput{}, fmt.Errorf("%s: %w", errCodeEmptyQuery, service.ErrEmptyQuestion)
	}

	limit := input.Limit
	if limit <= 0 {
		limit = s.defaultSearchLimit
	}

	results, err := s.search.Search(ctx, query, limit)
	if err != nil {
		return nil, SearchDocsOutput{}, fmt.Errorf("%s: %w", errCodeInternal, err)
	}
	if len(results) == 0 {
		return nil, SearchDocsOutput{}, fmt.Errorf("%s: no documentation matched query %q", errCodeNoResults, query)
	}

	return nil, SearchDocsOutput{
		Query:   query,
		Results: toSearchHits(results),
	}, nil
}

func toSearchHits(results []document.SearchResult) []SearchHit {
	hits := make([]SearchHit, len(results))
	for i, result := range results {
		hits[i] = SearchHit{
			Title:    result.Title(),
			Path:     result.Path(),
			Snippet:  result.Snippet(),
			Score:    result.Score(),
			Citation: result.Citation(),
		}
	}
	return hits
}
