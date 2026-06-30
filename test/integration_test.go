package integration_test

import (
	"strings"
	"testing"
)

func TestIntegrationAnswerDevURL(t *testing.T) {
	h := newServerHarness(t, harnessOptions{})
	defer h.close()

	answer := h.answerQuestion("What is dev url?")

	assertContains(t, answer.Answer, "dev.google.com", "answer")
	assertContains(t, answer.Snippet, "dev.google.com", "snippet")
}

func TestIntegrationAnswerDevTimeout(t *testing.T) {
	h := newServerHarness(t, harnessOptions{})
	defer h.close()

	answer := h.answerQuestion("What is dev timeout?")

	assertContains(t, answer.Answer, "60sec", "answer")
	assertContains(t, answer.Snippet, "60sec", "snippet")
}

func TestIntegrationAnswersUseCorrectSourceFiles(t *testing.T) {
	h := newServerHarness(t, harnessOptions{})
	defer h.close()

	urlAnswer := h.answerQuestion("What is dev url?")
	if !strings.Contains(urlAnswer.Path, "urls.md") {
		t.Fatalf("url answer path = %q, want urls.md", urlAnswer.Path)
	}

	timeoutAnswer := h.answerQuestion("What is dev timeout?")
	if !strings.Contains(timeoutAnswer.Path, "config.md") {
		t.Fatalf("timeout answer path = %q, want config.md", timeoutAnswer.Path)
	}
}
