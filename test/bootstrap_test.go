package integration_test_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/index"
	"github.com/rnk/ai-tools/internal/loader"
	"github.com/rnk/ai-tools/internal/parser"
)

func TestBootstrapLoadsConfiguredDocuments(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docPath := filepath.Join(dir, "guide.md")
	if err := os.WriteFile(docPath, []byte("# Guide\n\ncontent\n"), 0o644); err != nil {
		t.Fatalf("write doc: %v", err)
	}

	cfgPath := filepath.Join(dir, "config.yaml")
	cfgBody := "documents:\n  - " + docPath + "\nrefreshInterval: 60\n"
	if err := os.WriteFile(cfgPath, []byte(cfgBody), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	memoryIndex := index.NewMemoryIndex()
	documentLoader := loader.New(parser.NewMarkdownParser(parser.NewOSFileReader()))
	result, err := documentLoader.Load(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	memoryIndex.Reload(result.Documents)
	if memoryIndex.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", memoryIndex.Len())
	}
}

func TestExampleConfigExists(t *testing.T) {
	t.Parallel()

	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	configPath := filepath.Join(filepath.Dir(thisFile), "..", "configs", "config.yaml")

	if _, err := os.Stat(configPath); err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
}
