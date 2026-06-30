package loader_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/loader"
)

type stubParser struct {
	docs  map[string]document.Document
	errs  map[string]error
	calls []string
}

func (s *stubParser) ParseFile(ctx context.Context, path string) (document.Document, error) {
	if err := ctx.Err(); err != nil {
		return document.Document{}, err
	}

	s.calls = append(s.calls, path)

	if err := s.errs[path]; err != nil {
		return document.Document{}, err
	}

	doc, ok := s.docs[path]
	if !ok {
		return document.Document{}, errors.New("not stubbed")
	}
	return doc, nil
}

func (s *stubParser) ParseContent(ctx context.Context, path, content string) (document.Document, error) {
	return document.Document{}, errors.New("unexpected ParseContent call")
}

func mustDocument(t *testing.T, path, content string) document.Document {
	t.Helper()

	doc, err := document.New(path, content)
	if err != nil {
		t.Fatalf("document.New(%q) error = %v", path, err)
	}
	return doc
}

func TestDocumentLoaderLoadsAllConfiguredDocuments(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Documents:       []string{"/tmp/a.md", "/tmp/b.md"},
		RefreshInterval: time.Minute,
	}

	p := &stubParser{
		docs: map[string]document.Document{
			"/tmp/a.md": mustDocument(t, "/tmp/a.md", "a"),
			"/tmp/b.md": mustDocument(t, "/tmp/b.md", "b"),
		},
	}

	l := loader.New(p)
	result, err := l.Load(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if result.HasErrors() {
		t.Fatalf("HasErrors() = true, want false: %+v", result.Errors)
	}
	if len(result.Documents) != 2 {
		t.Fatalf("len(Documents) = %d, want 2", len(result.Documents))
	}
	if len(p.calls) != 2 {
		t.Fatalf("parser calls = %d, want 2", len(p.calls))
	}
}

func TestDocumentLoaderContinuesAfterFailures(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Documents:       []string{"/tmp/ok.md", "/tmp/bad.md", "/tmp/also-ok.md"},
		RefreshInterval: time.Minute,
	}

	p := &stubParser{
		docs: map[string]document.Document{
			"/tmp/ok.md":      mustDocument(t, "/tmp/ok.md", "ok"),
			"/tmp/also-ok.md": mustDocument(t, "/tmp/also-ok.md", "also"),
		},
		errs: map[string]error{
			"/tmp/bad.md": errors.New("parse failed"),
		},
	}

	result, err := loader.New(p).Load(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(result.Documents) != 2 {
		t.Fatalf("len(Documents) = %d, want 2", len(result.Documents))
	}
	if len(result.Errors) != 1 {
		t.Fatalf("len(Errors) = %d, want 1", len(result.Errors))
	}
	if result.Errors[0].Path != "/tmp/bad.md" {
		t.Fatalf("error path = %q", result.Errors[0].Path)
	}
	if !strings.Contains(result.Errors[0].Error(), "parse failed") {
		t.Fatalf("error = %q", result.Errors[0].Error())
	}
}

func TestDocumentLoaderAllFailed(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Documents:       []string{"/tmp/a.md"},
		RefreshInterval: time.Minute,
	}

	p := &stubParser{
		errs: map[string]error{
			"/tmp/a.md": errors.New("boom"),
		},
	}

	result, err := loader.New(p).Load(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !result.AllFailed() {
		t.Fatal("AllFailed() = false, want true")
	}
	if len(result.Documents) != 0 {
		t.Fatalf("len(Documents) = %d, want 0", len(result.Documents))
	}
}

func TestDocumentLoaderRespectsContextCancellation(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Documents:       []string{"/tmp/a.md", "/tmp/b.md"},
		RefreshInterval: time.Minute,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := loader.New(&stubParser{}).Load(ctx, cfg)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestDocumentLoaderReturnsPartialResultOnMidLoopCancellation(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Documents:       []string{"/tmp/a.md", "/tmp/b.md"},
		RefreshInterval: time.Minute,
	}

	ctx, cancel := context.WithCancel(context.Background())
	p := &cancelAfterFirstParser{
		inner: &stubParser{
			docs: map[string]document.Document{
				"/tmp/a.md": mustDocument(t, "/tmp/a.md", "a"),
			},
		},
		cancel: cancel,
	}

	result, err := loader.New(p).Load(ctx, cfg)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if len(result.Documents) != 1 {
		t.Fatalf("len(Documents) = %d, want 1", len(result.Documents))
	}
}

type cancelAfterFirstParser struct {
	inner  *stubParser
	cancel context.CancelFunc
	calls  int
}

func (p *cancelAfterFirstParser) ParseFile(ctx context.Context, path string) (document.Document, error) {
	p.calls++
	doc, err := p.inner.ParseFile(ctx, path)
	if err != nil {
		return doc, err
	}
	if p.calls == 1 {
		p.cancel()
	}
	return doc, err
}

func (p *cancelAfterFirstParser) ParseContent(ctx context.Context, path, content string) (document.Document, error) {
	return p.inner.ParseContent(ctx, path, content)
}

func TestNewPanicsOnNilParser(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for nil parser")
		}
	}()

	loader.New(nil)
}

func TestLoadErrorUnwrap(t *testing.T) {
	t.Parallel()

	root := errors.New("root cause")
	err := loader.LoadError{Path: "/tmp/x.md", Err: root}

	if !errors.Is(err, root) {
		t.Fatal("errors.Is should find root cause")
	}
}
