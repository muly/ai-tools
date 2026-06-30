// Package snippet builds excerpt text around matching document lines.
package snippet

import "strings"

const DefaultMaxLength = 300

// BuildAroundLine returns an excerpt centered on center with 1-based line bounds.
func BuildAroundLine(lines []string, center, maxLength int) (text string, startLine, endLine int) {
	if maxLength <= 0 {
		maxLength = DefaultMaxLength
	}

	start := max(center-1, 0)
	end := min(center+1, len(lines)-1)

	text = strings.TrimSpace(strings.Join(lines[start:end+1], "\n"))
	if text == "" {
		text = strings.TrimSpace(lines[center])
	}
	if text == "" {
		text = "No preview available."
	}
	if len(text) > maxLength {
		text = text[:maxLength]
	}

	return text, start + 1, end + 1
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
