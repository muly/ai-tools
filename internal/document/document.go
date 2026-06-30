package document

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"time"

	"github.com/rnk/ai-tools/internal/pathutil"
)

// ID is a stable, opaque document identifier derived from the source path.
type ID string

// Source describes where a document was loaded from.
type Source struct {
	path string
	uri  string
}

// NewSource constructs a source from an on-disk path and optional URI.
// When uri is empty, URI() derives doc://<id> from the document ID.
func NewSource(path, uri string) (Source, error) {
	normalized, err := normalizePath(path)
	if err != nil {
		return Source{}, err
	}

	return Source{
		path: normalized,
		uri:  strings.TrimSpace(uri),
	}, nil
}

// Path returns the normalized filesystem path.
func (s Source) Path() string {
	return s.path
}

// URI returns the configured URI or an empty string when unset.
func (s Source) ConfiguredURI() string {
	return s.uri
}

// Document is an indexed markdown document.
type Document struct {
	id        ID
	source    Source
	content   string
	metadata  Metadata
	sections  []Section
	modified  time.Time
	hasModTime bool
}

// NewID derives a deterministic document ID from path.
func NewID(path string) (ID, error) {
	normalized, err := normalizePath(path)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256([]byte(normalized))
	return ID(hex.EncodeToString(sum[:16])), nil
}

// New constructs a document from path and raw markdown content.
func New(path, content string) (Document, error) {
	return NewWithURI(path, content, "")
}

// NewWithURI constructs a document with an optional custom URI.
func NewWithURI(path, content, uri string) (Document, error) {
	source, err := NewSource(path, uri)
	if err != nil {
		return Document{}, err
	}

	id, err := NewID(path)
	if err != nil {
		return Document{}, err
	}

	return Document{
		id:       id,
		source:   source,
		content:  content,
		metadata: NewMetadata("", "", nil),
		sections: nil,
	}, nil
}

// NewWithMetadata constructs a document with metadata already attached.
func NewWithMetadata(path, content string, metadata Metadata) (Document, error) {
	doc, err := New(path, content)
	if err != nil {
		return Document{}, err
	}
	doc.metadata = metadata
	return doc, nil
}

// ID returns the stable document identifier.
func (d Document) ID() ID {
	return d.id
}

// Source returns the document source reference.
func (d Document) Source() Source {
	return d.source
}

// Path returns the normalized document path.
func (d Document) Path() string {
	return d.source.path
}

// URI returns the MCP-friendly document URI.
func (d Document) URI() string {
	if d.source.uri != "" {
		return d.source.uri
	}
	return "doc://" + string(d.id)
}

// Content returns the raw markdown body.
func (d Document) Content() string {
	return d.content
}

// Metadata returns document metadata.
func (d Document) Metadata() Metadata {
	return d.metadata
}

// Sections returns a defensive copy of parsed sections.
func (d Document) Sections() []Section {
	return cloneSections(d.sections)
}

// Modified returns the last-known modification time and whether it is set.
func (d Document) Modified() (time.Time, bool) {
	return d.modified, d.hasModTime
}

// Title returns metadata title, or a title derived from the file name.
func (d Document) Title() string {
	if title := d.metadata.Title(); title != "" {
		return title
	}

	base := filepath.Base(d.source.path)
	ext := filepath.Ext(base)
	if ext == "" {
		return base
	}
	return strings.TrimSuffix(base, ext)
}

// ByteLen returns the raw content size in bytes.
func (d Document) ByteLen() int {
	return len(d.content)
}

// LineCount returns the number of lines in the raw content.
func (d Document) LineCount() int {
	if d.content == "" {
		return 0
	}
	return strings.Count(d.content, "\n") + 1
}

// SectionCount returns the number of parsed sections.
func (d Document) SectionCount() int {
	return len(d.sections)
}

// SectionByAnchor finds a section by anchor.
func (d Document) SectionByAnchor(anchor string) (Section, bool) {
	anchor = strings.TrimSpace(anchor)
	for _, section := range d.sections {
		if section.Anchor() == anchor {
			return section, true
		}
	}
	return Section{}, false
}

// SectionContainingLine finds the deepest section that contains line.
func (d Document) SectionContainingLine(line int) (Section, bool) {
	var (
		match Section
		found bool
		depth int
	)

	for _, section := range d.sections {
		if !section.ContainsLine(line) {
			continue
		}
		if !found || section.Level() > depth {
			match = section
			depth = section.Level()
			found = true
		}
	}

	return match, found
}

// WithMetadata returns a copy of the document with replaced metadata.
func (d Document) WithMetadata(metadata Metadata) Document {
	d.metadata = metadata
	return d
}

// WithSections returns a copy of the document with replaced sections.
func (d Document) WithSections(sections []Section) Document {
	d.sections = cloneSections(sections)
	return d
}

// WithModified returns a copy of the document with a modification timestamp.
func (d Document) WithModified(modified time.Time) Document {
	d.modified = modified
	d.hasModTime = true
	return d
}

func normalizePath(path string) (string, error) {
	return pathutil.Absolute(path)
}

func cloneStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, len(values))
	copy(out, values)
	return out
}

func cloneStringMap(values map[string]string) map[string]string {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]string, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}

func cloneSections(sections []Section) []Section {
	if len(sections) == 0 {
		return nil
	}
	out := make([]Section, len(sections))
	copy(out, sections)
	return out
}
