package integration_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rnk/ai-tools/internal/config"
)

func TestIntegrationEmptyQuestionReturnsError(t *testing.T) {
	h := newServerHarness(t, harnessOptions{})
	defer h.close()

	h.answerQuestionExpectError("  ", "empty_question")
}

func TestIntegrationUnknownQuestionReturnsError(t *testing.T) {
	h := newServerHarness(t, harnessOptions{})
	defer h.close()

	h.answerQuestionExpectError("What is the Mars colonization policy?", "no_answer")
}

func TestIntegrationEmptySearchQueryReturnsError(t *testing.T) {
	h := newServerHarness(t, harnessOptions{})
	defer h.close()

	h.searchDocsExpectError("  ", "empty_query")
}

func TestIntegrationSearchWithNoMatchesReturnsError(t *testing.T) {
	h := newServerHarness(t, harnessOptions{})
	defer h.close()

	h.searchDocsExpectError("xyzzy nonexistent phrase", "no_results")
}

func TestIntegrationConfigRejectsMissingDocumentAtStartup(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	missing := filepath.Join(dir, "missing.md")
	writeFile(t, cfgPath, `documents:
  - `+missing+`
refreshInterval: 60
`)

	_, err := config.Load(cfgPath)
	if err == nil {
		t.Fatal("config.Load() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "missing.md") || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestIntegrationConfigRejectsMissingCompanionDocument(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	urlsPath := filepath.Join(dir, "urls.md")
	writeFile(t, urlsPath, "dev url: dev.google.com\n")

	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, `documents:
  - `+urlsPath+`
  - `+filepath.Join(dir, "absent.md")+`
refreshInterval: 60
`)

	_, err := config.Load(cfgPath)
	if err == nil {
		t.Fatal("config.Load() error = nil, want error for absent.md")
	}
}

func TestIntegrationMissingFileAfterStartupSurfacesOnReload(t *testing.T) {
	h := newServerHarness(t, harnessOptions{skipWatcher: true})
	defer h.close()

	assertContains(t, h.answerQuestion("What is dev url?").Answer, "dev.google.com", "initial url answer")

	h.deleteURLs()
	h.reload(context.Background())

	answer := h.answerQuestion("What is dev url?")
	if strings.Contains(answer.Answer, "dev.google.com") {
		t.Fatalf("answer still contains dev.google.com after urls.md removed: %q", answer.Answer)
	}

	assertContains(t, h.answerQuestion("What is dev timeout?").Answer, "60sec", "timeout answer")
}
