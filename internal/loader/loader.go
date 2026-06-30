package loader

import (
	"context"
	"fmt"

	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/parser"
)

// Loader loads configured markdown files into domain documents.
type Loader interface {
	Load(ctx context.Context, cfg config.Config) (Result, error)
}

// LoadError describes a single document that failed to load.
type LoadError struct {
	Path string
	Err  error
}

// Error implements the error interface.
func (e LoadError) Error() string {
	return fmt.Sprintf("load document %q: %v", e.Path, e.Err)
}

// Unwrap supports errors.Is and errors.As.
func (e LoadError) Unwrap() error {
	return e.Err
}

// Result contains successfully loaded documents and per-file failures.
type Result struct {
	Documents []document.Document
	Errors    []LoadError
}

// HasErrors reports whether any configured document failed to load.
func (r Result) HasErrors() bool {
	return len(r.Errors) > 0
}

// AllFailed reports whether every configured document failed to load.
func (r Result) AllFailed() bool {
	return len(r.Documents) == 0 && len(r.Errors) > 0
}

// DocumentLoader loads documents using an injected parser.
type DocumentLoader struct {
	parser parser.Parser
}

var _ Loader = (*DocumentLoader)(nil)

// New constructs a DocumentLoader with the given parser.
func New(p parser.Parser) *DocumentLoader {
	if p == nil {
		panic("loader: Parser must not be nil")
	}
	return &DocumentLoader{parser: p}
}

// Load parses every document path in cfg and collects successes and failures.
// Loading continues after individual file failures. The returned error is
// non-nil only for request-scoped failures such as context cancellation.
func (l *DocumentLoader) Load(ctx context.Context, cfg config.Config) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	result := Result{
		Documents: make([]document.Document, 0, len(cfg.Documents)),
	}

	for _, path := range cfg.Documents {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		doc, err := l.parser.ParseFile(ctx, path)
		if err != nil {
			result.Errors = append(result.Errors, LoadError{Path: path, Err: err})
			continue
		}

		result.Documents = append(result.Documents, doc)
	}

	return result, nil
}
