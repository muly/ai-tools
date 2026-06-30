package mcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rnk/ai-tools/internal/document"
	docmcp "github.com/rnk/ai-tools/internal/mcp"
	"github.com/rnk/ai-tools/internal/search"
	"github.com/rnk/ai-tools/internal/service"
)

type stubEngine struct {
	results []document.SearchResult
	err     error
}

func (s *stubEngine) Search(ctx context.Context, query string, limit int) ([]document.SearchResult, error) {
	if s.err != nil {
		return nil, s.err
	}
	if limit > 0 && len(s.results) > limit {
		return s.results[:limit], nil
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

func newTestServer(t *testing.T, engine search.SearchEngine) *docmcp.Server {
	t.Helper()

	srv, err := docmcp.New(service.NewQuestionService(engine), engine)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return srv
}

func connectClient(t *testing.T, srv *docmcp.Server) *mcpsdk.ClientSession {
	t.Helper()

	ctx := context.Background()
	transport1, transport2 := mcpsdk.NewInMemoryTransports()
	if _, err := srv.MCPServer().Connect(ctx, transport1, nil); err != nil {
		t.Fatalf("Connect() error = %v", err)
	}

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "v0.0.1"}, nil)
	session, err := client.Connect(ctx, transport2, nil)
	if err != nil {
		t.Fatalf("client Connect() error = %v", err)
	}
	return session
}

func TestServerRegistersTools(t *testing.T) {
	t.Parallel()

	engine := &stubEngine{}
	session := connectClient(t, newTestServer(t, engine))
	defer session.Close()

	ctx := context.Background()
	var names []string
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			t.Fatalf("Tools() error = %v", err)
		}
		names = append(names, tool.Name)
	}

	if len(names) != 2 {
		t.Fatalf("tool count = %d, want 2", len(names))
	}
}

func TestAnswerQuestionTool(t *testing.T) {
	t.Parallel()

	result := mustSearchResult(t, "/tmp/guide.md", "Guide", "deploy with make release", 120)
	engine := &stubEngine{results: []document.SearchResult{result}}
	session := connectClient(t, newTestServer(t, engine))
	defer session.Close()

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "answer_question",
		Arguments: map[string]any{"question": "how do I deploy?"},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if res.IsError {
		t.Fatalf("tool returned error: %+v", res)
	}

	var output docmcp.AnswerQuestionOutput
	decodeStructured(t, res, &output)

	if output.Snippet != "deploy with make release" {
		t.Fatalf("Snippet() = %q", output.Snippet)
	}
	if output.Title != "Guide" {
		t.Fatalf("Title() = %q", output.Title)
	}
	if output.Score != 120 {
		t.Fatalf("Score() = %v", output.Score)
	}
}

func TestAnswerQuestionEmptyQuestion(t *testing.T) {
	t.Parallel()

	session := connectClient(t, newTestServer(t, &stubEngine{}))
	defer session.Close()

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "answer_question",
		Arguments: map[string]any{"question": "  "},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if !res.IsError {
		t.Fatal("IsError = false, want true")
	}
	assertToolErrorContains(t, res, "empty_question")
}

func assertToolErrorContains(t *testing.T, res *mcpsdk.CallToolResult, code string) {
	t.Helper()

	if len(res.Content) == 0 {
		t.Fatal("error content is empty")
	}
	text := res.Content[0].(*mcpsdk.TextContent).Text
	if !strings.Contains(text, code) {
		t.Fatalf("error text = %q, want substring %q", text, code)
	}
}

func TestSearchDocsTool(t *testing.T) {
	t.Parallel()

	engine := &stubEngine{results: []document.SearchResult{
		mustSearchResult(t, "/tmp/a.md", "A", "alpha snippet", 90),
		mustSearchResult(t, "/tmp/b.md", "B", "beta snippet", 40),
	}}
	session := connectClient(t, newTestServer(t, engine))
	defer session.Close()

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "search_docs",
		Arguments: map[string]any{"query": "alpha", "limit": 1},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if res.IsError {
		t.Fatalf("tool returned error: %+v", res)
	}

	var output docmcp.SearchDocsOutput
	decodeStructured(t, res, &output)

	if output.Query != "alpha" {
		t.Fatalf("Query = %q", output.Query)
	}
	if len(output.Results) != 1 {
		t.Fatalf("len(Results) = %d, want 1", len(output.Results))
	}
	if output.Results[0].Title != "A" {
		t.Fatalf("title = %q", output.Results[0].Title)
	}
}

func TestSearchDocsEmptyQuery(t *testing.T) {
	t.Parallel()

	session := connectClient(t, newTestServer(t, &stubEngine{}))
	defer session.Close()

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "search_docs",
		Arguments: map[string]any{"query": ""},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if !res.IsError {
		t.Fatal("IsError = false, want true")
	}
}

func TestSearchDocsNoResults(t *testing.T) {
	t.Parallel()

	session := connectClient(t, newTestServer(t, &stubEngine{results: nil}))
	defer session.Close()

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "search_docs",
		Arguments: map[string]any{"query": "missing"},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if !res.IsError {
		t.Fatal("IsError = false, want true")
	}
	assertToolErrorContains(t, res, "no_results")
}

func TestNewRejectsNilDependencies(t *testing.T) {
	t.Parallel()

	engine := &stubEngine{}
	_, err := docmcp.New(nil, engine)
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}

	_, err = docmcp.New(service.NewQuestionService(engine), nil)
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func TestAnswerQuestionNoAnswer(t *testing.T) {
	t.Parallel()

	session := connectClient(t, newTestServer(t, &stubEngine{results: nil}))
	defer session.Close()

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "answer_question",
		Arguments: map[string]any{"question": "anything"},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if !res.IsError {
		t.Fatal("IsError = false, want true")
	}
	assertToolErrorContains(t, res, "no_answer")
}

func TestSearchDocsPropagatesEngineError(t *testing.T) {
	t.Parallel()

	engine := &stubEngine{err: errors.New("backend down")}
	session := connectClient(t, newTestServer(t, engine))
	defer session.Close()

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "search_docs",
		Arguments: map[string]any{"query": "test"},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if !res.IsError {
		t.Fatal("IsError = false, want true")
	}
	assertToolErrorContains(t, res, "internal_error")
}

func decodeStructured(t *testing.T, res *mcpsdk.CallToolResult, target any) {
	t.Helper()

	if res.StructuredContent == nil {
		t.Fatal("StructuredContent is nil")
	}

	data, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
}
