package index

import "github.com/rnk/ai-tools/internal/document"

// Store holds indexed documents for search and reload workflows.
type Store interface {
	Len() int
	All() []document.Document
	Reload(docs []document.Document)
}

var _ Store = (*MemoryIndex)(nil)
