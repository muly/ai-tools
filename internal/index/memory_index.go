package index

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/snippet"
)

const (
	defaultSearchLimit = 20
	maxSnippetLength   = snippet.DefaultMaxLength
)

var tokenPattern = regexp.MustCompile(`[a-z0-9]+`)

type docIndex struct {
	doc   document.Document
	terms map[string]int
	lines []string
}

// MemoryIndex stores documents and supports concurrent search.
type MemoryIndex struct {
	mu       sync.RWMutex
	docs     map[document.ID]*docIndex
	inverted map[string]map[document.ID]int
}

// NewMemoryIndex constructs an empty in-memory index.
func NewMemoryIndex() *MemoryIndex {
	return &MemoryIndex{
		docs:     make(map[document.ID]*docIndex),
		inverted: make(map[string]map[document.ID]int),
	}
}

// Len returns the number of indexed documents.
func (idx *MemoryIndex) Len() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.docs)
}

// Get returns a document by ID.
func (idx *MemoryIndex) Get(id document.ID) (document.Document, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	entry, ok := idx.docs[id]
	if !ok {
		return document.Document{}, false
	}
	return entry.doc, true
}

// All returns a snapshot of all indexed documents.
func (idx *MemoryIndex) All() []document.Document {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	docs := make([]document.Document, 0, len(idx.docs))
	for _, entry := range idx.docs {
		docs = append(docs, entry.doc)
	}
	return docs
}

// Add inserts or replaces a document in the index.
func (idx *MemoryIndex) Add(doc document.Document) error {
	if doc.ID() == "" {
		return errors.New("document id must not be empty")
	}

	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.removeLocked(doc.ID())
	idx.addLocked(doc)
	return nil
}

// Remove deletes a document from the index. It reports whether the document existed.
func (idx *MemoryIndex) Remove(id document.ID) bool {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	return idx.removeLocked(id)
}

// Reload replaces the entire index with the provided documents.
func (idx *MemoryIndex) Reload(docs []document.Document) {
	docsByID := make(map[document.ID]*docIndex, len(docs))
	inverted := make(map[string]map[document.ID]int)

	for _, doc := range docs {
		if doc.ID() == "" {
			continue
		}
		entry := buildDocIndex(doc)
		docsByID[doc.ID()] = entry
		for term, freq := range entry.terms {
			if inverted[term] == nil {
				inverted[term] = make(map[document.ID]int)
			}
			inverted[term][doc.ID()] = freq
		}
	}

	idx.mu.Lock()
	idx.docs = docsByID
	idx.inverted = inverted
	idx.mu.Unlock()
}

// Search finds documents matching the query and returns ranked results.
func (idx *MemoryIndex) Search(query string, limit int) ([]document.SearchResult, error) {
	queryTerms := uniqueTerms(tokenize(query))
	if len(queryTerms) == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = defaultSearchLimit
	}

	idx.mu.RLock()
	defer idx.mu.RUnlock()

	if len(idx.docs) == 0 {
		return nil, nil
	}

	scores := make(map[document.ID]float64)
	for _, term := range queryTerms {
		postings, ok := idx.inverted[term]
		if !ok {
			continue
		}

		df := len(postings)
		idf := math.Log(float64(len(idx.docs)+1)/float64(df+1)) + 1
		for docID, tf := range postings {
			scores[docID] += float64(tf) * idf
		}
	}

	if len(scores) == 0 {
		return nil, nil
	}

	ranked := rankScores(scores)
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}

	results := make([]document.SearchResult, 0, len(ranked))
	for _, scored := range ranked {
		entry := idx.docs[scored.id]
		if entry == nil {
			continue
		}

		result, err := buildSearchResult(entry, queryTerms, scored.score)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return results, nil
}

func (idx *MemoryIndex) addLocked(doc document.Document) {
	entry := buildDocIndex(doc)
	idx.docs[doc.ID()] = entry

	for term, freq := range entry.terms {
		if idx.inverted[term] == nil {
			idx.inverted[term] = make(map[document.ID]int)
		}
		idx.inverted[term][doc.ID()] = freq
	}
}

func (idx *MemoryIndex) removeLocked(id document.ID) bool {
	entry, ok := idx.docs[id]
	if !ok {
		return false
	}

	for term := range entry.terms {
		postings := idx.inverted[term]
		delete(postings, id)
		if len(postings) == 0 {
			delete(idx.inverted, term)
		}
	}

	delete(idx.docs, id)
	return true
}

func buildDocIndex(doc document.Document) *docIndex {
	freqs := make(map[string]int)

	addWeighted := func(text string, weight int) {
		for term, count := range termFrequency(tokenize(text)) {
			freqs[term] += count * weight
		}
	}

	addWeighted(doc.Title(), 3)
	addWeighted(doc.Metadata().Description(), 2)
	for _, tag := range doc.Metadata().Tags() {
		addWeighted(tag, 2)
	}
	for _, section := range doc.Sections() {
		addWeighted(section.Heading(), 2)
	}
	addWeighted(doc.Content(), 1)

	return &docIndex{
		doc:   doc,
		terms: freqs,
		lines: strings.Split(doc.Content(), "\n"),
	}
}

func buildSearchResult(entry *docIndex, queryTerms []string, score float64) (document.SearchResult, error) {
	snippet, startLine, endLine := snippetForTerms(entry.lines, queryTerms)
	match, err := document.NewMatchLocation(startLine, endLine)
	if err != nil {
		return document.SearchResult{}, fmt.Errorf("build match location: %w", err)
	}

	doc := entry.doc
	if section, ok := doc.SectionContainingLine(startLine); ok {
		return document.NewSearchResultWithSection(
			doc.ID(),
			doc.Source(),
			doc.Title(),
			score,
			snippet,
			match,
			section,
		)
	}

	return document.NewSearchResult(
		doc.ID(),
		doc.Source(),
		doc.Title(),
		score,
		snippet,
		match,
	)
}

func snippetForTerms(lines, terms []string) (string, int, int) {
	for i, line := range lines {
		lower := strings.ToLower(line)
		for _, term := range terms {
			if strings.Contains(lower, term) {
				return snippet.BuildAroundLine(lines, i, maxSnippetLength)
			}
		}
	}

	if len(lines) == 0 {
		return "No preview available.", 1, 1
	}

	return snippet.BuildAroundLine(lines, 0, maxSnippetLength)
}

type scoredDoc struct {
	id    document.ID
	score float64
}

func rankScores(scores map[document.ID]float64) []scoredDoc {
	ranked := make([]scoredDoc, 0, len(scores))
	for id, score := range scores {
		ranked = append(ranked, scoredDoc{id: id, score: score})
	}

	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].score == ranked[j].score {
			return ranked[i].id < ranked[j].id
		}
		return ranked[i].score > ranked[j].score
	})

	return ranked
}

func tokenize(text string) []string {
	return tokenPattern.FindAllString(strings.ToLower(text), -1)
}

func termFrequency(tokens []string) map[string]int {
	freq := make(map[string]int)
	for _, token := range tokens {
		if len(token) < 2 {
			continue
		}
		freq[token]++
	}
	return freq
}

func uniqueTerms(terms []string) []string {
	if len(terms) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(terms))
	unique := make([]string, 0, len(terms))
	for _, term := range terms {
		if len(term) < 2 {
			continue
		}
		if _, ok := seen[term]; ok {
			continue
		}
		seen[term] = struct{}{}
		unique = append(unique, term)
	}
	return unique
}
