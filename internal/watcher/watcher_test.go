package watcher_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/document"
	"github.com/rnk/ai-tools/internal/index"
	"github.com/rnk/ai-tools/internal/loader"
	"github.com/rnk/ai-tools/internal/watcher"
)

type fakeNotifier struct {
	mu      sync.Mutex
	added   []string
	events  chan fsnotify.Event
	errors  chan error
	closed  bool
}

func newFakeNotifier() *fakeNotifier {
	return &fakeNotifier{
		events: make(chan fsnotify.Event, 8),
		errors: make(chan error, 1),
	}
}

func (f *fakeNotifier) Add(path string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.added = append(f.added, path)
	return nil
}

func (f *fakeNotifier) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return nil
	}
	f.closed = true
	close(f.events)
	close(f.errors)
	return nil
}

func (f *fakeNotifier) Events() <-chan fsnotify.Event {
	return f.events
}

func (f *fakeNotifier) Errors() <-chan error {
	return f.errors
}

func (f *fakeNotifier) emit(event fsnotify.Event) {
	f.events <- event
}

type countingLoader struct {
	mu        sync.Mutex
	loadCount int
	docs      []document.Document
}

func (l *countingLoader) Load(ctx context.Context, cfg config.Config) (loader.Result, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.loadCount++
	return loader.Result{Documents: l.docs}, nil
}

func (l *countingLoader) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.loadCount
}

func mustDocument(t *testing.T, path, content string) document.Document {
	t.Helper()

	doc, err := document.New(path, content)
	if err != nil {
		t.Fatalf("document.New() error = %v", err)
	}
	return doc
}

func newTestWatcher(t *testing.T, cfg config.Config, l loader.Loader, idx *index.MemoryIndex, notifier *fakeNotifier) *watcher.Watcher {
	t.Helper()

	w, err := watcher.New(cfg, l, idx, notifier, watcher.WithDebounce(20*time.Millisecond))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return w
}

func TestWatcherRegistersParentDirectories(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := writeMarkdown(t, dir, "guide.md", "# Guide\n")

	cfg := config.Config{
		Documents:       []string{docPath},
		RefreshInterval: time.Hour,
	}

	notifier := newFakeNotifier()
	w, err := watcher.New(cfg, &countingLoader{}, index.NewMemoryIndex(), notifier)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_ = w

	if len(notifier.added) != 1 {
		t.Fatalf("len(added) = %d, want 1", len(notifier.added))
	}
	if notifier.added[0] != dir {
		t.Fatalf("added[0] = %q, want %q", notifier.added[0], dir)
	}
}

func TestWatcherReloadUpdatesMemoryIndex(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := writeMarkdown(t, dir, "guide.md", "# Guide\n")

	cfg := config.Config{
		Documents:       []string{docPath},
		RefreshInterval: time.Hour,
	}

	doc := mustDocument(t, docPath, "# Guide\nupdated\n")
	ldr := &countingLoader{docs: []document.Document{doc}}
	idx := index.NewMemoryIndex()
	w := newTestWatcher(t, cfg, ldr, idx, newFakeNotifier())

	if err := w.Reload(context.Background()); err != nil {
		t.Fatalf("Reload() error = %v", err)
	}
	if idx.Len() != 1 {
		t.Fatalf("index Len() = %d, want 1", idx.Len())
	}
	if ldr.count() != 1 {
		t.Fatalf("load count = %d, want 1", ldr.count())
	}
}

func TestWatcherReloadsOnFileEvent(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := writeMarkdown(t, dir, "guide.md", "# Guide\n")

	cfg := config.Config{
		Documents:       []string{docPath},
		RefreshInterval: time.Hour,
	}

	ldr := &countingLoader{docs: []document.Document{mustDocument(t, docPath, "# Guide\n")}}
	idx := index.NewMemoryIndex()
	notifier := newFakeNotifier()
	w := newTestWatcher(t, cfg, ldr, idx, notifier)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- w.Run(ctx)
	}()

	notifier.emit(fsnotify.Event{Name: docPath, Op: fsnotify.Write})

	waitFor(t, func() bool {
		return ldr.count() >= 1
	})

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run() error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for watcher shutdown")
	}
}

func TestWatcherIgnoresUnconfiguredFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := writeMarkdown(t, dir, "guide.md", "# Guide\n")
	otherPath := writeMarkdown(t, dir, "other.md", "# Other\n")

	cfg := config.Config{
		Documents:       []string{docPath},
		RefreshInterval: time.Hour,
	}

	ldr := &countingLoader{docs: []document.Document{mustDocument(t, docPath, "# Guide\n")}}
	notifier := newFakeNotifier()
	w := newTestWatcher(t, cfg, ldr, index.NewMemoryIndex(), notifier)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = w.Run(ctx) }()

	notifier.emit(fsnotify.Event{Name: otherPath, Op: fsnotify.Write})
	time.Sleep(50 * time.Millisecond)

	if ldr.count() != 0 {
		t.Fatalf("load count = %d, want 0", ldr.count())
	}

	cancel()
}

func TestWatcherDebouncesRapidEvents(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := writeMarkdown(t, dir, "guide.md", "# Guide\n")

	cfg := config.Config{
		Documents:       []string{docPath},
		RefreshInterval: time.Hour,
	}

	ldr := &countingLoader{docs: []document.Document{mustDocument(t, docPath, "# Guide\n")}}
	notifier := newFakeNotifier()
	w := newTestWatcher(t, cfg, ldr, index.NewMemoryIndex(), notifier)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = w.Run(ctx) }()

	for i := 0; i < 5; i++ {
		notifier.emit(fsnotify.Event{Name: docPath, Op: fsnotify.Write})
	}

	waitFor(t, func() bool {
		return ldr.count() >= 1
	})
	time.Sleep(80 * time.Millisecond)

	if ldr.count() != 1 {
		t.Fatalf("load count = %d, want 1", ldr.count())
	}

	cancel()
}

func TestWatcherPeriodicRefresh(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := writeMarkdown(t, dir, "guide.md", "# Guide\n")

	cfg := config.Config{
		Documents:       []string{docPath},
		RefreshInterval: 30 * time.Millisecond,
	}

	ldr := &countingLoader{docs: []document.Document{mustDocument(t, docPath, "# Guide\n")}}
	notifier := newFakeNotifier()
	w := newTestWatcher(t, cfg, ldr, index.NewMemoryIndex(), notifier)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = w.Run(ctx) }()

	waitFor(t, func() bool {
		return ldr.count() >= 1
	})

	cancel()
}

func TestNewRejectsNilDependencies(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Documents:       []string{"/tmp/a.md"},
		RefreshInterval: time.Minute,
	}

	_, err := watcher.New(cfg, nil, index.NewMemoryIndex(), newFakeNotifier())
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func writeMarkdown(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	return path
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}
