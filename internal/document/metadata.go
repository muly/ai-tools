package document

import "strings"

// Metadata holds document-level attributes, typically from YAML front matter.
type Metadata struct {
	title       string
	description string
	tags        []string
	extra       map[string]string
}

// NewMetadata returns metadata with optional title, description, and tags.
func NewMetadata(title, description string, tags []string) Metadata {
	return Metadata{
		title:       strings.TrimSpace(title),
		description: strings.TrimSpace(description),
		tags:        cloneStrings(tags),
	}
}

// Title returns the document title.
func (m Metadata) Title() string {
	return m.title
}

// Description returns the document description.
func (m Metadata) Description() string {
	return m.description
}

// Tags returns a defensive copy of document tags.
func (m Metadata) Tags() []string {
	return cloneStrings(m.tags)
}

// Extra returns a defensive copy of additional front-matter fields.
func (m Metadata) Extra() map[string]string {
	return cloneStringMap(m.extra)
}

// HasTag reports whether the metadata includes tag (case-sensitive).
func (m Metadata) HasTag(tag string) bool {
	for _, t := range m.tags {
		if t == tag {
			return true
		}
	}
	return false
}

// WithTitle returns a copy of metadata with an updated title.
func (m Metadata) WithTitle(title string) Metadata {
	m.title = strings.TrimSpace(title)
	return m
}

// WithDescription returns a copy of metadata with an updated description.
func (m Metadata) WithDescription(description string) Metadata {
	m.description = strings.TrimSpace(description)
	return m
}

// WithTags returns a copy of metadata with replaced tags.
func (m Metadata) WithTags(tags []string) Metadata {
	m.tags = cloneStrings(tags)
	return m
}

// WithExtraField returns a copy of metadata with one extra key/value pair.
func (m Metadata) WithExtraField(key, value string) Metadata {
	extra := cloneStringMap(m.extra)
	if extra == nil {
		extra = make(map[string]string)
	}
	extra[key] = value
	m.extra = extra
	return m
}

// IsZero reports whether metadata carries no meaningful values.
func (m Metadata) IsZero() bool {
	return m.title == "" && m.description == "" && len(m.tags) == 0 && len(m.extra) == 0
}
