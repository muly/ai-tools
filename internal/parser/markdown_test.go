package parser_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rnk/ai-tools/internal/parser"
)

type fakeReader struct {
	files    map[string][]byte
	modTimes map[string]time.Time
	readErr  map[string]error
	statErr  map[string]error
}

func (f fakeReader) Read(path string) ([]byte, error) {
	if err := f.readErr[path]; err != nil {
		return nil, err
	}
	data, ok := f.files[path]
	if !ok {
		return nil, errors.New("file not found")
	}
	return data, nil
}

func (f fakeReader) ModTime(path string) (time.Time, error) {
	if err := f.statErr[path]; err != nil {
		return time.Time{}, err
	}
	if ts, ok := f.modTimes[path]; ok {
		return ts, nil
	}
	return time.Time{}, errors.New("mod time not found")
}

func TestMarkdownParserParseContent(t *testing.T) {
	t.Parallel()

	const content = `---
title: Guide
description: A guide
tags:
  - go
  - mcp
author: rnk
---

# Intro

Welcome.

## Setup

Install it.

# Outro

Done.
`

	p := parser.NewMarkdownParser(fakeReader{})
	doc, err := p.ParseContent(context.Background(), "/tmp/guide.md", content)
	if err != nil {
		t.Fatalf("ParseContent() error = %v", err)
	}

	if doc.Title() != "Guide" {
		t.Fatalf("Title() = %q, want Guide", doc.Title())
	}
	if doc.Metadata().Description() != "A guide" {
		t.Fatalf("Description() = %q", doc.Metadata().Description())
	}
	if !doc.Metadata().HasTag("mcp") {
		t.Fatal("expected mcp tag")
	}
	if doc.Metadata().Extra()["author"] != "rnk" {
		t.Fatalf("author = %q", doc.Metadata().Extra()["author"])
	}
	if doc.SectionCount() != 3 {
		t.Fatalf("SectionCount() = %d, want 3", doc.SectionCount())
	}

	intro, ok := doc.SectionByAnchor("intro")
	if !ok {
		t.Fatal("intro section not found")
	}
	if intro.StartLine() != 10 || intro.EndLine() != 17 {
		t.Fatalf("intro lines = %d-%d, want 10-17", intro.StartLine(), intro.EndLine())
	}

	setup, ok := doc.SectionByAnchor("setup")
	if !ok {
		t.Fatal("setup section not found")
	}
	if setup.StartLine() != 14 || setup.EndLine() != 17 {
		t.Fatalf("setup lines = %d-%d, want 14-17", setup.StartLine(), setup.EndLine())
	}
}

func TestMarkdownParserWithoutFrontMatter(t *testing.T) {
	t.Parallel()

	content := "# Hello\n\nBody\n"
	p := parser.NewMarkdownParser(fakeReader{})

	doc, err := p.ParseContent(context.Background(), "/tmp/hello.md", content)
	if err != nil {
		t.Fatalf("ParseContent() error = %v", err)
	}

	if doc.Title() != "hello" {
		t.Fatalf("Title() = %q, want hello", doc.Title())
	}
	if doc.SectionCount() != 1 {
		t.Fatalf("SectionCount() = %d, want 1", doc.SectionCount())
	}
}

func TestMarkdownParserDuplicateHeadingAnchors(t *testing.T) {
	t.Parallel()

	content := "# Notes\n\nA\n\n# Notes\n\nB\n"
	p := parser.NewMarkdownParser(fakeReader{})

	doc, err := p.ParseContent(context.Background(), "/tmp/dup.md", content)
	if err != nil {
		t.Fatalf("ParseContent() error = %v", err)
	}

	if _, ok := doc.SectionByAnchor("notes"); !ok {
		t.Fatal("expected notes anchor")
	}
	if _, ok := doc.SectionByAnchor("notes-2"); !ok {
		t.Fatal("expected notes-2 anchor")
	}
}

func TestMarkdownParserRejectsInvalidUTF8(t *testing.T) {
	t.Parallel()

	p := parser.NewMarkdownParser(fakeReader{})
	_, err := p.ParseContent(context.Background(), "/tmp/bad.md", "hello \xff world")
	if err == nil {
		t.Fatal("ParseContent() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "UTF-8") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestMarkdownParserRejectsUnclosedFrontMatter(t *testing.T) {
	t.Parallel()

	p := parser.NewMarkdownParser(fakeReader{})
	_, err := p.ParseContent(context.Background(), "/tmp/bad.md", "---\ntitle: x\n# Heading\n")
	if err == nil {
		t.Fatal("ParseContent() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "unclosed front matter") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestMarkdownParserParseFile(t *testing.T) {
	t.Parallel()

	path := "/tmp/guide.md"
	modified := time.Date(2026, 6, 26, 10, 0, 0, 0, time.UTC)
	reader := fakeReader{
		files: map[string][]byte{
			path: []byte("# Title\n\nBody\n"),
		},
		modTimes: map[string]time.Time{
			path: modified,
		},
	}

	p := parser.NewMarkdownParser(reader)
	doc, err := p.ParseFile(context.Background(), path)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}

	got, ok := doc.Modified()
	if !ok {
		t.Fatal("Modified() ok = false, want true")
	}
	if !got.Equal(modified) {
		t.Fatalf("Modified() = %v, want %v", got, modified)
	}
}

func TestMarkdownParserPropagatesReadError(t *testing.T) {
	t.Parallel()

	path := "/tmp/missing.md"
	reader := fakeReader{
		readErr: map[string]error{
			path: errors.New("permission denied"),
		},
	}

	p := parser.NewMarkdownParser(reader)
	_, err := p.ParseFile(context.Background(), path)
	if err == nil {
		t.Fatal("ParseFile() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestMarkdownParserRespectsContextCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	p := parser.NewMarkdownParser(fakeReader{})
	_, err := p.ParseContent(ctx, "/tmp/x.md", "# X\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestMarkdownParserStripsBOM(t *testing.T) {
	t.Parallel()

	content := "\uFEFF# Title\n"
	p := parser.NewMarkdownParser(fakeReader{})

	doc, err := p.ParseContent(context.Background(), "/tmp/bom.md", content)
	if err != nil {
		t.Fatalf("ParseContent() error = %v", err)
	}
	if doc.SectionCount() != 1 {
		t.Fatalf("SectionCount() = %d, want 1", doc.SectionCount())
	}
}

func TestNewMarkdownParserPanicsOnNilReader(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for nil reader")
		}
	}()

	parser.NewMarkdownParser(nil)
}

func TestOSFileReaderReadAndModTime(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(path, []byte("# File\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	reader := parser.NewOSFileReader()
	data, err := reader.Read(path)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if string(data) != "# File\n" {
		t.Fatalf("Read() = %q", string(data))
	}

	if _, err := reader.ModTime(path); err != nil {
		t.Fatalf("ModTime() error = %v", err)
	}
}
