package document

import (
	"errors"
	"fmt"
	"strings"
)

// MatchLocation identifies where a search hit occurred in a document.
type MatchLocation struct {
	startLine int
	endLine   int
}

// NewMatchLocation constructs a validated line range.
func NewMatchLocation(startLine, endLine int) (MatchLocation, error) {
	if startLine < 1 {
		return MatchLocation{}, fmt.Errorf("match start line must be >= 1, got %d", startLine)
	}
	if endLine < startLine {
		return MatchLocation{}, fmt.Errorf("match end line %d must be >= start line %d", endLine, startLine)
	}
	return MatchLocation{startLine: startLine, endLine: endLine}, nil
}

// StartLine returns the 1-based start line, inclusive.
func (m MatchLocation) StartLine() int {
	return m.startLine
}

// EndLine returns the 1-based end line, inclusive.
func (m MatchLocation) EndLine() int {
	return m.endLine
}

// IsZero reports whether the match location was not set.
func (m MatchLocation) IsZero() bool {
	return m.startLine == 0 && m.endLine == 0
}

// SearchResult is a ranked search hit suitable for MCP tool responses.
type SearchResult struct {
	documentID ID
	source     Source
	title      string
	section    Section
	hasSection bool
	score      float64
	snippet    string
	match      MatchLocation
}

// NewSearchResult constructs a validated search result.
func NewSearchResult(documentID ID, source Source, title string, score float64, snippet string, match MatchLocation) (SearchResult, error) {
	if documentID == "" {
		return SearchResult{}, errors.New("document id must not be empty")
	}
	if score < 0 {
		return SearchResult{}, fmt.Errorf("score must be >= 0, got %v", score)
	}
	snippet = strings.TrimSpace(snippet)
	if snippet == "" {
		return SearchResult{}, errors.New("snippet must not be empty")
	}
	if match.IsZero() {
		return SearchResult{}, errors.New("match location must be set")
	}

	return SearchResult{
		documentID: documentID,
		source:     source,
		title:      strings.TrimSpace(title),
		score:      score,
		snippet:    snippet,
		match:      match,
	}, nil
}

// NewSearchResultWithSection constructs a search result tied to a section.
func NewSearchResultWithSection(documentID ID, source Source, title string, score float64, snippet string, match MatchLocation, section Section) (SearchResult, error) {
	result, err := NewSearchResult(documentID, source, title, score, snippet, match)
	if err != nil {
		return SearchResult{}, err
	}
	if section.IsZero() {
		return SearchResult{}, errors.New("section must be set")
	}
	result.section = section
	result.hasSection = true
	return result, nil
}

// DocumentID returns the matched document identifier.
func (r SearchResult) DocumentID() ID {
	return r.documentID
}

// Source returns the matched document source.
func (r SearchResult) Source() Source {
	return r.source
}

// Path returns the matched document path.
func (r SearchResult) Path() string {
	return r.source.path
}

// Title returns the matched document title.
func (r SearchResult) Title() string {
	return r.title
}

// Score returns the relevance score.
func (r SearchResult) Score() float64 {
	return r.score
}

// Snippet returns the excerpt shown to the client.
func (r SearchResult) Snippet() string {
	return r.snippet
}

// Match returns the line range of the hit.
func (r SearchResult) Match() MatchLocation {
	return r.match
}

// Section returns the matched section and whether one is attached.
func (r SearchResult) Section() (Section, bool) {
	if !r.hasSection {
		return Section{}, false
	}
	return r.section, true
}

// HasSection reports whether the result is scoped to a section.
func (r SearchResult) HasSection() bool {
	return r.hasSection
}

// Citation returns a compact citation string for tool output.
func (r SearchResult) Citation() string {
	if heading, ok := r.SectionHeading(); ok {
		return fmt.Sprintf("%s > %s", r.Path(), heading)
	}
	return r.Path()
}

// SectionHeading returns the section heading when present.
func (r SearchResult) SectionHeading() (string, bool) {
	if !r.hasSection {
		return "", false
	}
	return r.section.Heading(), true
}
