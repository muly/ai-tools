package document

import (
	"errors"
	"fmt"
	"strings"
)

// Section represents a heading-delimited slice of a document.
type Section struct {
	level     int
	anchor    string
	heading   string
	startLine int
	endLine   int
}

// NewSection constructs a validated section.
func NewSection(level int, anchor, heading string, startLine, endLine int) (Section, error) {
	anchor = strings.TrimSpace(anchor)
	heading = strings.TrimSpace(heading)

	if level < 1 || level > 6 {
		return Section{}, fmt.Errorf("section level must be between 1 and 6, got %d", level)
	}
	if anchor == "" {
		return Section{}, errors.New("section anchor must not be empty")
	}
	if startLine < 1 {
		return Section{}, fmt.Errorf("section start line must be >= 1, got %d", startLine)
	}
	if endLine < startLine {
		return Section{}, fmt.Errorf("section end line %d must be >= start line %d", endLine, startLine)
	}

	return Section{
		level:     level,
		anchor:    anchor,
		heading:   heading,
		startLine: startLine,
		endLine:   endLine,
	}, nil
}

// Level returns the heading level (1-6).
func (s Section) Level() int {
	return s.level
}

// Anchor returns the stable section anchor.
func (s Section) Anchor() string {
	return s.anchor
}

// Heading returns the section heading text.
func (s Section) Heading() string {
	return s.heading
}

// StartLine returns the 1-based start line, inclusive.
func (s Section) StartLine() int {
	return s.startLine
}

// EndLine returns the 1-based end line, inclusive.
func (s Section) EndLine() int {
	return s.endLine
}

// LineCount returns the number of lines covered by the section.
func (s Section) LineCount() int {
	return s.endLine - s.startLine + 1
}

// ContainsLine reports whether line is inside the section.
func (s Section) ContainsLine(line int) bool {
	return line >= s.startLine && line <= s.endLine
}

// IsZero reports whether the section was not populated.
func (s Section) IsZero() bool {
	return s.anchor == ""
}
