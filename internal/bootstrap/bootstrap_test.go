package bootstrap_test

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/rnk/ai-tools/internal/bootstrap"
	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/index"
	"github.com/rnk/ai-tools/internal/loader"
	"github.com/rnk/ai-tools/internal/parser"
)

func TestIndexRejectsEmptyStore(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Documents:       []string{"/tmp/missing.md"},
		RefreshInterval: 60,
	}

	err := bootstrap.Index(
		context.Background(),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		loader.New(parser.NewMarkdownParser(parser.NewOSFileReader())),
		index.NewMemoryIndex(),
		cfg,
	)
	if err == nil {
		t.Fatal("Index() error = nil, want error")
	}
}
