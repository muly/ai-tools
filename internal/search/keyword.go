package search

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/snippet"
)

const (
	defaultSearchLimit = 20
	maxSnippetLength   = snippet.DefaultMaxLength

	ScoreExactPhrase  = 100
	ScoreExactKeyword = 50
	ScorePartialMatch = 20
	ScoreOccurrence   = 5
)

var keywordSplitPattern = regexp.MustCompile(`\s+`)

// KeywordSearch ranks documents using rule-based keyword scoring.
type KeywordSearch struct {
	corpus Corpus
}

var _ SearchEngine = (*KeywordSearch)(nil)

// NewKeywordSearch constructs a keyword search engine over the given corpus.
func NewKeywordSearch(corpus Corpus) *KeywordSearch {
	if corpus == nil {
		panic("search: Corpus must not be nil")
	}
	return &KeywordSearch{corpus: corpus}
}

// Search returns documents ranked by keyword relevance.
func (s *KeywordSearch) Search(ctx context.Context, query string, limit int) ([]document.SearchResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = defaultSearchLimit
	}

	keywords := splitKeywords(query)
	normalizedQuery := normalizeQuery(query)
	scored := make([]scoredResult, 0)

	for _, doc := range s.corpus.Documents() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		text := searchableText(doc)
		score := scoreText(text, normalizedQuery, keywords)
		if score <= 0 {
			continue
		}

		result, err := buildResult(doc, query, keywords, score)
		if err != nil {
			return nil, fmt.Errorf("build search result for %q: %w", doc.Path(), err)
		}
		scored = append(scored, scoredResult{result: result, score: score, path: doc.Path()})
	}

	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].path < scored[j].path
		}
		return scored[i].score > scored[j].score
	})

	if len(scored) > limit {
		scored = scored[:limit]
	}

	results := make([]document.SearchResult, len(scored))
	for i, item := range scored {
		results[i] = item.result
	}
	return results, nil
}

type scoredResult struct {
	result document.SearchResult
	score  float64
	path   string
}

func scoreText(text, query string, keywords []string) float64 {
	lower := strings.ToLower(text)
	queryLower := normalizeQuery(query)

	var score float64
	if len(keywords) > 1 {
		score += float64(countSubstring(lower, queryLower)) * ScoreExactPhrase
	}

	for _, keyword := range keywords {
		exact, partial := countKeywordMatches(lower, keyword)
		score += float64(exact) * ScoreExactKeyword
		score += float64(partial) * ScorePartialMatch
		score += float64(exact+partial) * ScoreOccurrence
	}

	return score
}

func countSubstring(text, needle string) int {
	if needle == "" {
		return 0
	}
	return strings.Count(text, needle)
}

func countKeywordMatches(text, keyword string) (exact, partial int) {
	if keyword == "" {
		return 0, 0
	}

	start := 0
	for {
		idx := strings.Index(text[start:], keyword)
		if idx == -1 {
			return exact, partial
		}

		pos := start + idx
		if isWordMatch(text, pos, len(keyword)) {
			exact++
		} else {
			partial++
		}
		start = pos + len(keyword)
	}
}

func isWordMatch(text string, start, length int) bool {
	if start > 0 && isAlphanumeric(text[start-1]) {
		return false
	}
	end := start + length
	if end < len(text) && isAlphanumeric(text[end]) {
		return false
	}
	return true
}

func isAlphanumeric(b byte) bool {
	r := rune(b)
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func splitKeywords(query string) []string {
	parts := keywordSplitPattern.Split(strings.TrimSpace(query), -1)
	keywords := make([]string, 0, len(parts))
	for _, part := range parts {
		part = normalizeToken(strings.TrimSpace(part))
		if part == "" {
			continue
		}
		keywords = append(keywords, part)
	}
	return keywords
}

func normalizeQuery(query string) string {
	return normalizeToken(strings.TrimSpace(query))
}

func normalizeToken(token string) string {
	token = strings.ToLower(token)
	return strings.Trim(token, ".,?!;:\"'()[]{}")
}

func searchableText(doc document.Document) string {
	var b strings.Builder

	write := func(part string) {
		part = strings.TrimSpace(part)
		if part == "" {
			return
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(part)
	}

	write(doc.Title())
	write(doc.Metadata().Description())
	for _, tag := range doc.Metadata().Tags() {
		write(tag)
	}
	for _, section := range doc.Sections() {
		write(section.Heading())
	}
	write(doc.Content())

	return b.String()
}

func buildResult(doc document.Document, query string, keywords []string, score float64) (document.SearchResult, error) {
	lines := strings.Split(doc.Content(), "\n")
	snippet, startLine, endLine := snippetForQuery(lines, query, keywords)
	match, err := document.NewMatchLocation(startLine, endLine)
	if err != nil {
		return document.SearchResult{}, err
	}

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

func snippetForQuery(lines []string, query string, keywords []string) (string, int, int) {
	queryLower := normalizeQuery(query)

	for i, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, queryLower) {
			return snippet.BuildAroundLine(lines, i, maxSnippetLength)
		}
		for _, keyword := range keywords {
			if strings.Contains(lower, keyword) {
				return snippet.BuildAroundLine(lines, i, maxSnippetLength)
			}
		}
	}

	if len(lines) == 0 {
		return "No preview available.", 1, 1
	}
	return snippet.BuildAroundLine(lines, 0, maxSnippetLength)
}
