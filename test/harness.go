package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rnk/ai-tools/internal/bootstrap"
	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/index"
	"github.com/rnk/ai-tools/internal/loader"
	docmcp "github.com/rnk/ai-tools/internal/mcp"
	"github.com/rnk/ai-tools/internal/parser"
	"github.com/rnk/ai-tools/internal/search"
	"github.com/rnk/ai-tools/internal/service"
	"github.com/rnk/ai-tools/internal/watcher"
)

const defaultRefreshInterval = 3600

type serverHarness struct {
	t           *testing.T
	dir         string
	urlsPath    string
	configPath  string
	cfgYAMLPath string
	cfg         config.Config
	index       *index.MemoryIndex
	loader      loader.Loader
	watcher     *watcher.Watcher
	mcpServer   *docmcp.Server
	session     *mcpsdk.ClientSession
}

type harnessOptions struct {
	urlsContent    string
	configContent  string
	refreshSeconds int
	skipWatcher    bool
}

func newServerHarness(t *testing.T, opts harnessOptions) *serverHarness {
	t.Helper()

	if opts.refreshSeconds <= 0 {
		opts.refreshSeconds = defaultRefreshInterval
	}
	if opts.urlsContent == "" {
		opts.urlsContent = "dev url: dev.google.com\n"
	}
	if opts.configContent == "" {
		opts.configContent = "dev timeout: 60sec\n"
	}

	dir := t.TempDir()
	urlsPath := filepath.Join(dir, "urls.md")
	configDocPath := filepath.Join(dir, "config.md")
	cfgYAMLPath := filepath.Join(dir, "config.yaml")

	writeFile(t, urlsPath, opts.urlsContent)
	writeFile(t, configDocPath, opts.configContent)
	writeFile(t, cfgYAMLPath, fmt.Sprintf(`documents:
  - %s
  - %s
refreshInterval: %d
`, urlsPath, configDocPath, opts.refreshSeconds))

	cfg, err := config.Load(cfgYAMLPath)
	if err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}

	fileReader := parser.NewOSFileReader()
	markdownParser := parser.NewMarkdownParser(fileReader)
	documentLoader := loader.New(markdownParser)
	memoryIndex := index.NewMemoryIndex()

	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := bootstrap.Index(ctx, logger, documentLoader, memoryIndex, cfg); err != nil {
		t.Fatalf("bootstrap.Index() error = %v", err)
	}

	keywordSearch := search.NewKeywordSearch(search.IndexCorpus{Index: memoryIndex})
	questionService := service.NewQuestionService(keywordSearch)

	mcpServer, err := docmcp.New(questionService, keywordSearch)
	if err != nil {
		t.Fatalf("mcp.New() error = %v", err)
	}

	h := &serverHarness{
		t:           t,
		dir:         dir,
		urlsPath:    urlsPath,
		configPath:  configDocPath,
		cfgYAMLPath: cfgYAMLPath,
		cfg:         cfg,
		index:       memoryIndex,
		loader:      documentLoader,
		mcpServer:   mcpServer,
	}

	if !opts.skipWatcher {
		notifier, err := watcher.NewFSNotify()
		if err != nil {
			t.Fatalf("NewFSNotify() error = %v", err)
		}
		docWatcher, err := watcher.New(
			cfg,
			documentLoader,
			memoryIndex,
			notifier,
			watcher.WithDebounce(20*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("watcher.New() error = %v", err)
		}
		h.watcher = docWatcher
	}

	h.session = connectMCPClient(t, mcpServer)
	return h
}

func (h *serverHarness) close() {
	h.t.Helper()
	if h.session != nil {
		h.session.Close()
	}
}

func (h *serverHarness) answerQuestion(question string) docmcp.AnswerQuestionOutput {
	h.t.Helper()

	res, err := h.session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "answer_question",
		Arguments: map[string]any{"question": question},
	})
	if err != nil {
		h.t.Fatalf("CallTool(answer_question) error = %v", err)
	}
	if res.IsError {
		h.t.Fatalf("answer_question returned error: %+v", res.Content)
	}

	var output docmcp.AnswerQuestionOutput
	decodeStructured(h.t, res, &output)
	return output
}

func (h *serverHarness) searchDocsExpectError(query string, code string) {
	h.t.Helper()

	res, err := h.session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "search_docs",
		Arguments: map[string]any{"query": query},
	})
	if err != nil {
		h.t.Fatalf("CallTool(search_docs) error = %v", err)
	}
	if !res.IsError {
		h.t.Fatal("search_docs IsError = false, want true")
	}
	text := res.Content[0].(*mcpsdk.TextContent).Text
	if !strings.Contains(text, code) {
		h.t.Fatalf("error text = %q, want substring %q", text, code)
	}
}

func (h *serverHarness) answerQuestionExpectError(question string, code string) {
	h.t.Helper()

	res, err := h.session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "answer_question",
		Arguments: map[string]any{"question": question},
	})
	if err != nil {
		h.t.Fatalf("CallTool(answer_question) error = %v", err)
	}
	if !res.IsError {
		h.t.Fatal("answer_question IsError = false, want true")
	}
	if len(res.Content) == 0 {
		h.t.Fatal("error content is empty")
	}
	text := res.Content[0].(*mcpsdk.TextContent).Text
	if !strings.Contains(text, code) {
		h.t.Fatalf("error text = %q, want substring %q", text, code)
	}
}

func (h *serverHarness) reload(ctx context.Context) {
	h.t.Helper()

	if h.watcher != nil {
		if err := h.watcher.Reload(ctx); err != nil {
			h.t.Fatalf("watcher.Reload() error = %v", err)
		}
		return
	}

	result, err := h.loader.Load(ctx, h.cfg)
	if err != nil {
		h.t.Fatalf("loader.Load() error = %v", err)
	}
	h.index.Reload(result.Documents)
}

func (h *serverHarness) updateURLs(content string) {
	h.t.Helper()
	writeFile(h.t, h.urlsPath, content)
}

func (h *serverHarness) deleteURLs() {
	h.t.Helper()
	if err := os.Remove(h.urlsPath); err != nil {
		h.t.Fatalf("Remove() error = %v", err)
	}
}

func connectMCPClient(t *testing.T, srv *docmcp.Server) *mcpsdk.ClientSession {
	t.Helper()

	ctx := context.Background()
	transport1, transport2 := mcpsdk.NewInMemoryTransports()
	if _, err := srv.MCPServer().Connect(ctx, transport1, nil); err != nil {
		t.Fatalf("Connect() error = %v", err)
	}

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "integration-test", Version: "v0.0.1"}, nil)
	session, err := client.Connect(ctx, transport2, nil)
	if err != nil {
		t.Fatalf("client Connect() error = %v", err)
	}
	return session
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

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}

func assertContains(t *testing.T, haystack, needle, field string) {
	t.Helper()

	if !strings.Contains(haystack, needle) {
		t.Fatalf("%s = %q, want substring %q", field, haystack, needle)
	}
}
