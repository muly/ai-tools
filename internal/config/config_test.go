package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rnk/ai-tools/internal/config"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file %q: %v", path, err)
	}

	return path
}

func writeConfig(t *testing.T, dir string, body string) string {
	t.Helper()
	return writeFile(t, dir, "config.yaml", body)
}

func TestLoadValidConfig(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	doc1 := writeFile(t, dir, "a.md", "# A\n")
	doc2 := writeFile(t, dir, "b.md", "# B\n")

	cfgPath := writeConfig(t, dir, `
documents:
  - `+doc1+`
  - `+doc2+`
refreshInterval: 60
`)

	got, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(got.Documents) != 2 {
		t.Fatalf("Documents len = %d, want 2", len(got.Documents))
	}

	if got.RefreshInterval != 60*time.Second {
		t.Fatalf("RefreshInterval = %v, want 60s", got.RefreshInterval)
	}
}

func TestLoadMissingConfigFile(t *testing.T) {
	t.Parallel()

	_, err := config.Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}

	if !strings.Contains(err.Error(), `read config`) {
		t.Fatalf("error = %q, want read config prefix", err)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	t.Parallel()

	cfgPath := writeConfig(t, t.TempDir(), "documents: [\nrefreshInterval: 60\n")

	_, err := config.Load(cfgPath)
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "parse config") {
		t.Fatalf("error = %q, want parse config prefix", err)
	}
}

func TestLoadRefreshIntervalMustBePositive(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	doc := writeFile(t, dir, "doc.md", "# Doc\n")

	tests := []struct {
		name  string
		value string
	}{
		{name: "zero", value: "0"},
		{name: "negative", value: "-5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfgPath := writeConfig(t, dir, `
documents:
  - `+doc+`
refreshInterval: `+tt.value+`
`)

			_, err := config.Load(cfgPath)
			if err == nil {
				t.Fatal("Load() error = nil, want error")
			}

			if !strings.Contains(err.Error(), "refreshInterval must be greater than 0") {
				t.Fatalf("error = %q, want refreshInterval validation message", err)
			}
		})
	}
}

func TestLoadDocumentMustExist(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := writeConfig(t, dir, `
documents:
  - `+filepath.Join(dir, "missing.md")+`
refreshInterval: 30
`)

	_, err := config.Load(cfgPath)
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "file does not exist") {
		t.Fatalf("error = %q, want file does not exist message", err)
	}
}

func TestLoadDocumentMustBeFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := writeConfig(t, dir, `
documents:
  - `+dir+`
refreshInterval: 30
`)

	_, err := config.Load(cfgPath)
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "expected a file") {
		t.Fatalf("error = %q, want directory rejection message", err)
	}
}

func TestLoadDocumentsMustNotBeEmpty(t *testing.T) {
	t.Parallel()

	cfgPath := writeConfig(t, t.TempDir(), `
documents: []
refreshInterval: 30
`)

	_, err := config.Load(cfgPath)
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "at least one path") {
		t.Fatalf("error = %q, want empty documents message", err)
	}
}

func TestLoadExpandsHomeDirectory(t *testing.T) {
	t.Parallel()

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir() error = %v", err)
	}

	dir := filepath.Join(home, "doc-serve-mcp-config-test")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(dir)
	})

	doc := writeFile(t, dir, "home.md", "# Home\n")
	cfgPath := writeConfig(t, dir, `
documents:
  - ~/doc-serve-mcp-config-test/home.md
refreshInterval: 45
`)

	got, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got.RefreshInterval != 45*time.Second {
		t.Fatalf("RefreshInterval = %v, want 45s", got.RefreshInterval)
	}

	if len(got.Documents) != 1 {
		t.Fatalf("Documents len = %d, want 1", len(got.Documents))
	}

	expanded, err := filepath.Abs(doc)
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}

	// Config keeps original paths from YAML; existence check uses expanded path.
	if got.Documents[0] != "~/doc-serve-mcp-config-test/home.md" {
		t.Fatalf("Documents[0] = %q, want original yaml path", got.Documents[0])
	}

	_ = expanded
}
