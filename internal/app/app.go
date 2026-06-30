// Package app is the composition root for doc-serve-mcp.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/rnk/ai-tools/internal/bootstrap"
	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/index"
	"github.com/rnk/ai-tools/internal/loader"
	"github.com/rnk/ai-tools/internal/mcp"
	"github.com/rnk/ai-tools/internal/parser"
	"github.com/rnk/ai-tools/internal/search"
	"github.com/rnk/ai-tools/internal/service"
	"github.com/rnk/ai-tools/internal/watcher"
)

// Application wires and runs doc-serve-mcp components.
type Application struct {
	cfg       config.Config
	logger    *slog.Logger
	index     *index.MemoryIndex
	search    *search.KeywordSearch
	questions *service.QuestionService
	watcher   *watcher.Watcher
	mcp       *mcp.Server
}

// New loads configuration and wires application dependencies.
func New(ctx context.Context, configPath string, logger *slog.Logger) (*Application, error) {
	if logger == nil {
		return nil, errors.New("logger must not be nil")
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	fileReader := parser.NewOSFileReader()
	markdownParser := parser.NewMarkdownParser(fileReader)
	documentLoader := loader.New(markdownParser)
	memoryIndex := index.NewMemoryIndex()

	if err := bootstrap.Index(ctx, logger, documentLoader, memoryIndex, cfg); err != nil {
		return nil, err
	}

	keywordSearch := search.NewKeywordSearch(search.IndexCorpus{Index: memoryIndex})
	questionService := service.NewQuestionService(keywordSearch)

	notifier, err := watcher.NewFSNotify()
	if err != nil {
		return nil, fmt.Errorf("create filesystem notifier: %w", err)
	}

	docWatcher, err := watcher.New(
		cfg,
		documentLoader,
		memoryIndex,
		notifier,
		watcher.WithLogger(watcher.SlogAdapter{Logger: logger}),
	)
	if err != nil {
		_ = notifier.Close()
		return nil, fmt.Errorf("create watcher: %w", err)
	}

	mcpServer, err := mcp.New(questionService, keywordSearch)
	if err != nil {
		_ = notifier.Close()
		return nil, fmt.Errorf("create mcp server: %w", err)
	}

	logger.Info("application initialized",
		"documents", len(cfg.Documents),
		"indexed", memoryIndex.Len(),
		"refresh_interval", cfg.RefreshInterval.String(),
	)

	return &Application{
		cfg:       cfg,
		logger:    logger,
		index:     memoryIndex,
		search:    keywordSearch,
		questions: questionService,
		watcher:   docWatcher,
		mcp:       mcpServer,
	}, nil
}

// Run starts the watcher and MCP stdio server until the context is cancelled.
func (a *Application) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 2)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := a.watcher.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			errCh <- fmt.Errorf("watcher: %w", err)
			cancel()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		a.logger.Info("mcp server starting", "transport", "stdio")
		if err := a.mcp.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			errCh <- fmt.Errorf("mcp server: %w", err)
			cancel()
		}
	}()

	var runErr error
	select {
	case <-ctx.Done():
		runErr = ctx.Err()
	case err := <-errCh:
		runErr = err
	}

	cancel()
	wg.Wait()

	if errors.Is(runErr, context.Canceled) {
		a.logger.Info("application stopped")
		return nil
	}
	return runErr
}
