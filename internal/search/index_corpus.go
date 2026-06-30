package search

import (
	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/index"
)

// IndexCorpus adapts a document store to the Corpus interface.
type IndexCorpus struct {
	Index index.Store
}

var _ Corpus = IndexCorpus{}

// Documents returns all documents held by the index.
func (c IndexCorpus) Documents() []document.Document {
	if c.Index == nil {
		return nil
	}
	return c.Index.All()
}
