package parser

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/rnk/ai-tools/internal/document"
	"gopkg.in/yaml.v3"
)

var headingPattern = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*$`)

// MarkdownParser parses markdown files into documents.
type MarkdownParser struct {
	reader FileReader
}

var _ Parser = (*MarkdownParser)(nil)

// NewMarkdownParser constructs a parser with an injected file reader.
func NewMarkdownParser(reader FileReader) *MarkdownParser {
	if reader == nil {
		panic("parser: FileReader must not be nil")
	}
	return &MarkdownParser{reader: reader}
}

// ParseFile reads a UTF-8 markdown file and returns a parsed document.
func (p *MarkdownParser) ParseFile(ctx context.Context, path string) (document.Document, error) {
	if err := ctx.Err(); err != nil {
		return document.Document{}, err
	}

	data, err := p.reader.Read(path)
	if err != nil {
		return document.Document{}, err
	}

	doc, err := p.ParseContent(ctx, path, string(data))
	if err != nil {
		return document.Document{}, err
	}

	modified, err := p.reader.ModTime(path)
	if err != nil {
		return document.Document{}, err
	}

	return doc.WithModified(modified), nil
}

// ParseContent parses markdown content for the given path.
func (p *MarkdownParser) ParseContent(ctx context.Context, path, content string) (document.Document, error) {
	if err := ctx.Err(); err != nil {
		return document.Document{}, err
	}

	content, err := normalizeUTF8(content)
	if err != nil {
		return document.Document{}, fmt.Errorf("parse %q: %w", path, err)
	}

	frontMatter, bodyStartLine, err := splitFrontMatter(content)
	if err != nil {
		return document.Document{}, fmt.Errorf("parse %q: %w", path, err)
	}

	metadata, err := metadataFromFrontMatter(frontMatter)
	if err != nil {
		return document.Document{}, fmt.Errorf("parse %q: %w", path, err)
	}

	sections, err := extractSections(content, bodyStartLine)
	if err != nil {
		return document.Document{}, fmt.Errorf("parse %q: %w", path, err)
	}

	doc, err := document.NewWithMetadata(path, content, metadata)
	if err != nil {
		return document.Document{}, fmt.Errorf("parse %q: %w", path, err)
	}

	return doc.WithSections(sections), nil
}

func normalizeUTF8(content string) (string, error) {
	content = strings.TrimPrefix(content, "\uFEFF")
	if !utf8.ValidString(content) {
		return "", errors.New("content is not valid UTF-8")
	}
	return content, nil
}

func splitFrontMatter(content string) (string, int, error) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || trimLine(lines[0]) != "---" {
		return "", 1, nil
	}

	for i := 1; i < len(lines); i++ {
		if trimLine(lines[i]) != "---" {
			continue
		}

		return strings.Join(lines[1:i], "\n"), i + 2, nil
	}

	return "", 1, errors.New("unclosed front matter")
}

func trimLine(line string) string {
	return strings.TrimSpace(strings.TrimSuffix(line, "\r"))
}

func metadataFromFrontMatter(frontMatter string) (document.Metadata, error) {
	if strings.TrimSpace(frontMatter) == "" {
		return document.NewMetadata("", "", nil), nil
	}

	var raw map[string]any
	if err := yaml.Unmarshal([]byte(frontMatter), &raw); err != nil {
		return document.Metadata{}, fmt.Errorf("parse front matter: %w", err)
	}

	metadata := document.NewMetadata(
		stringValue(raw["title"]),
		stringValue(raw["description"]),
		stringSliceValue(raw["tags"]),
	)

	for key, value := range raw {
		switch key {
		case "title", "description", "tags":
			continue
		default:
			metadata = metadata.WithExtraField(key, fmt.Sprint(value))
		}
	}

	return metadata, nil
}

type heading struct {
	level   int
	text    string
	line    int
}

func extractSections(content string, bodyStartLine int) ([]document.Section, error) {
	lines := strings.Split(content, "\n")
	headings := make([]heading, 0)

	for i, line := range lines {
		matches := headingPattern.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		lineNumber := i + 1
		if lineNumber < bodyStartLine {
			continue
		}

		headings = append(headings, heading{
			level: len(matches[1]),
			text:  strings.TrimSpace(matches[2]),
			line:  lineNumber,
		})
	}

	if len(headings) == 0 {
		return nil, nil
	}

	usedAnchors := make(map[string]struct{})
	sections := make([]document.Section, 0, len(headings))
	lastLine := len(lines)

	for i, current := range headings {
		endLine := lastLine
		for j := i + 1; j < len(headings); j++ {
			if headings[j].level <= current.level {
				endLine = headings[j].line - 1
				break
			}
		}
		if endLine < current.line {
			endLine = current.line
		}

		anchor := uniqueAnchor(slugify(current.text), usedAnchors)
		section, err := document.NewSection(current.level, anchor, current.text, current.line, endLine)
		if err != nil {
			return nil, fmt.Errorf("section %q at line %d: %w", current.text, current.line, err)
		}
		sections = append(sections, section)
	}

	return sections, nil
}

func slugify(value string) string {
	value = strings.ToLower(value)
	var b strings.Builder
	lastDash := false

	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '-' || r == '_':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}

	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "section"
	}
	return out
}

func uniqueAnchor(base string, used map[string]struct{}) string {
	if base == "" {
		base = "section"
	}

	anchor := base
	for i := 2; ; i++ {
		if _, exists := used[anchor]; !exists {
			used[anchor] = struct{}{}
			return anchor
		}
		anchor = fmt.Sprintf("%s-%d", base, i)
	}
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func stringSliceValue(value any) []string {
	if value == nil {
		return nil
	}

	switch typed := value.(type) {
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if s := strings.TrimSpace(fmt.Sprint(item)); s != "" {
				out = append(out, s)
			}
		}
		return out
	case []string:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if s := strings.TrimSpace(item); s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		parts := strings.Split(typed, ",")
		out := make([]string, 0, len(parts))
		for _, part := range parts {
			if s := strings.TrimSpace(part); s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		if s := strings.TrimSpace(fmt.Sprint(typed)); s != "" {
			return []string{s}
		}
		return nil
	}
}
