package search

import (
	"context"

	"github.com/rnk/ai-tools/internal/document"
)

// SearchEngine finds and ranks documents for a query.
// KeywordSearch and future SemanticSearch both implement this interface.
type SearchEngine interface {
	Search(ctx context.Context, query string, limit int) ([]document.SearchResult, error)
}

// Corpus provides documents to search over.
type Corpus interface {
	Documents() []document.Document
}
