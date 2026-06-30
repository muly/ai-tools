package app_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rnk/ai-tools/internal/app"
)

func TestNewInitializesApplication(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := filepath.Join(dir, "guide.md")
	if err := os.WriteFile(docPath, []byte("# Guide\n\ncontent\n"), 0o644); err != nil {
		t.Fatalf("write doc: %v", err)
	}

	cfgPath := filepath.Join(dir, "config.yaml")
	cfg := `
documents:
  - ` + docPath + `
refreshInterval: 60
`
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	application, err := app.New(context.Background(), cfgPath, logger)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if application == nil {
		t.Fatal("application is nil")
	}
}

func TestNewRejectsMissingConfig(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	_, err := app.New(context.Background(), filepath.Join(t.TempDir(), "missing.yaml"), logger)
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func TestRunStopsOnContextCancellation(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := filepath.Join(dir, "guide.md")
	if err := os.WriteFile(docPath, []byte("# Guide\n\ncontent\n"), 0o644); err != nil {
		t.Fatalf("write doc: %v", err)
	}

	cfgPath := filepath.Join(dir, "config.yaml")
	cfg := `
documents:
  - ` + docPath + `
refreshInterval: 3600
`
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	application, err := app.New(context.Background(), cfgPath, logger)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- application.Run(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Run to stop")
	}
}
