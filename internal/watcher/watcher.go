package watcher

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/index"
	"github.com/rnk/ai-tools/internal/loader"
	"github.com/rnk/ai-tools/internal/pathutil"
)

const defaultDebounce = 500 * time.Millisecond

// FileNotifier watches filesystem changes. It is implemented by FSNotify in
// production and fakes in tests.
type FileNotifier interface {
	Add(path string) error
	Close() error
	Events() <-chan fsnotify.Event
	Errors() <-chan error
}

// FSNotify wraps github.com/fsnotify/fsnotify.
type FSNotify struct {
	watcher *fsnotify.Watcher
}

// NewFSNotify constructs a filesystem notifier.
func NewFSNotify() (*FSNotify, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create fsnotify watcher: %w", err)
	}
	return &FSNotify{watcher: watcher}, nil
}

// Add registers a path with fsnotify.
func (f *FSNotify) Add(path string) error {
	if err := f.watcher.Add(path); err != nil {
		return fmt.Errorf("watch %q: %w", path, err)
	}
	return nil
}

// Close stops the notifier.
func (f *FSNotify) Close() error {
	return f.watcher.Close()
}

// Events returns the fsnotify event channel.
func (f *FSNotify) Events() <-chan fsnotify.Event {
	return f.watcher.Events
}

// Errors returns the fsnotify error channel.
func (f *FSNotify) Errors() <-chan error {
	return f.watcher.Errors
}

// Logger records watcher activity.
type Logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

// Watcher monitors configured markdown files and reloads the memory index.
type Watcher struct {
	cfg          config.Config
	loader       loader.Loader
	index        index.Store
	notifier     FileNotifier
	logger       Logger
	debounce     time.Duration
	paths        map[string]struct{}
	directories  map[string]struct{}
	reloadCh     chan struct{}
	wg           sync.WaitGroup
	reloadWG     sync.WaitGroup
	reloadMu     sync.Mutex
}

// Option configures Watcher.
type Option func(*Watcher)

// WithDebounce sets the reload debounce interval.
func WithDebounce(interval time.Duration) Option {
	return func(w *Watcher) {
		w.debounce = interval
	}
}

// WithLogger sets the watcher logger.
func WithLogger(logger Logger) Option {
	return func(w *Watcher) {
		w.logger = logger
	}
}

// New constructs a Watcher with injected dependencies.
func New(cfg config.Config, l loader.Loader, idx index.Store, notifier FileNotifier, opts ...Option) (*Watcher, error) {
	if l == nil {
		return nil, errors.New("loader must not be nil")
	}
	if idx == nil {
		return nil, errors.New("index must not be nil")
	}
	if notifier == nil {
		return nil, errors.New("notifier must not be nil")
	}

	paths, directories, err := resolveWatchTargets(cfg.Documents)
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		cfg:         cfg,
		loader:      l,
		index:       idx,
		notifier:    notifier,
		debounce:    defaultDebounce,
		paths:       paths,
		directories: directories,
		reloadCh:    make(chan struct{}, 1),
	}
	for _, opt := range opts {
		opt(w)
	}
	if w.debounce <= 0 {
		w.debounce = defaultDebounce
	}

	for dir := range w.directories {
		if err := notifier.Add(dir); err != nil {
			_ = notifier.Close()
			return nil, err
		}
	}

	return w, nil
}

// Run watches for changes until the context is cancelled.
func (w *Watcher) Run(ctx context.Context) error {
	w.startReloadCoordinator(ctx)

	ticker := time.NewTicker(w.cfg.RefreshInterval)
	defer ticker.Stop()
	defer w.notifier.Close()
	defer func() {
		w.wg.Wait()
		w.reloadWG.Wait()
	}()

	w.logInfo("watcher started", "documents", len(w.paths), "directories", len(w.directories))

	for {
		select {
		case <-ctx.Done():
			w.logInfo("watcher shutting down")
			return ctx.Err()
		case err := <-w.notifier.Errors():
			if err != nil {
				w.logError("filesystem watch error", "error", err)
				return fmt.Errorf("filesystem watch error: %w", err)
			}
		case event := <-w.notifier.Events():
			if w.shouldReload(event) {
				w.requestReload()
			}
		case <-ticker.C:
			w.requestReload()
		}
	}
}

// Reload loads configured documents and updates the memory index immediately.
func (w *Watcher) Reload(ctx context.Context) error {
	return w.performReload(ctx)
}

func (w *Watcher) startReloadCoordinator(ctx context.Context) {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()

		var timer *time.Timer
		for {
			select {
			case <-ctx.Done():
				if timer != nil {
					timer.Stop()
				}
				return
			case <-w.reloadCh:
				if timer != nil {
					timer.Stop()
				}
				timer = time.AfterFunc(w.debounce, func() {
					if err := w.performReload(ctx); err != nil && !errors.Is(err, context.Canceled) {
						w.logError("reload failed", "error", err)
					}
				})
			}
		}
	}()
}

func (w *Watcher) requestReload() {
	select {
	case w.reloadCh <- struct{}{}:
	default:
	}
}

func (w *Watcher) performReload(ctx context.Context) error {
	w.reloadMu.Lock()
	defer w.reloadMu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	w.reloadWG.Add(1)
	defer w.reloadWG.Done()

	result, err := w.loader.Load(ctx, w.cfg)
	if err != nil {
		return fmt.Errorf("load documents: %w", err)
	}

	w.index.Reload(result.Documents)
	w.logInfo("index reloaded", "documents", len(result.Documents), "errors", len(result.Errors))

	for _, loadErr := range result.Errors {
		w.logError("document load failed", "path", loadErr.Path, "error", loadErr.Err)
	}

	return nil
}

func (w *Watcher) shouldReload(event fsnotify.Event) bool {
	if !event.Has(fsnotify.Write) && !event.Has(fsnotify.Create) && !event.Has(fsnotify.Rename) {
		return false
	}

	normalized, err := filepath.Abs(filepath.Clean(event.Name))
	if err != nil {
		return false
	}

	_, ok := w.paths[normalized]
	return ok
}

func resolveWatchTargets(documents []string) (paths map[string]struct{}, directories map[string]struct{}, err error) {
	paths = make(map[string]struct{}, len(documents))
	directories = make(map[string]struct{}, len(documents))

	for _, documentPath := range documents {
		abs, err := normalizePath(documentPath)
		if err != nil {
			return nil, nil, fmt.Errorf("document %q: %w", documentPath, err)
		}

		paths[abs] = struct{}{}
		directories[filepath.Dir(abs)] = struct{}{}
	}

	return paths, directories, nil
}

func normalizePath(path string) (string, error) {
	return pathutil.Absolute(path)
}

func (w *Watcher) logInfo(msg string, args ...any) {
	if w.logger != nil {
		w.logger.Info(msg, args...)
	}
}

func (w *Watcher) logError(msg string, args ...any) {
	if w.logger != nil {
		w.logger.Error(msg, args...)
	}
}
