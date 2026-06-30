package parser

import (
	"context"
	"time"

	"github.com/rnk/ai-tools/internal/document"
)

// Parser reads and parses markdown into domain documents.
type Parser interface {
	ParseFile(ctx context.Context, path string) (document.Document, error)
	ParseContent(ctx context.Context, path, content string) (document.Document, error)
}

// FileReader loads raw file bytes and metadata. Implementations are injected
// into MarkdownParser for testability and alternate storage backends.
type FileReader interface {
	Read(path string) ([]byte, error)
	ModTime(path string) (time.Time, error)
}
