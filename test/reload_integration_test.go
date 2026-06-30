package integration_test

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestIntegrationReloadUpdatesAnswerAfterFileChange(t *testing.T) {
	h := newServerHarness(t, harnessOptions{skipWatcher: true})
	defer h.close()

	answer := h.answerQuestion("What is dev url?")
	assertContains(t, answer.Answer, "dev.google.com", "initial answer")

	h.updateURLs("dev url: staging.google.com\n")
	h.reload(context.Background())

	updated := h.answerQuestion("What is dev url?")
	assertContains(t, updated.Answer, "staging.google.com", "reloaded answer")
}

func TestIntegrationReloadUpdatesTimeoutAfterConfigChange(t *testing.T) {
	h := newServerHarness(t, harnessOptions{skipWatcher: true})
	defer h.close()

	assertContains(t, h.answerQuestion("What is dev timeout?").Answer, "60sec", "initial timeout")

	writeFile(t, h.configPath, "dev timeout: 120sec\n")
	h.reload(context.Background())

	assertContains(t, h.answerQuestion("What is dev timeout?").Answer, "120sec", "reloaded timeout")
}

func TestIntegrationWatcherReloadAfterFilesystemEvent(t *testing.T) {
	if testing.Short() {
		t.Skip("filesystem watcher integration is slow")
	}

	h := newServerHarness(t, harnessOptions{refreshSeconds: 1})
	defer h.close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- h.watcher.Run(ctx)
	}()

	assertContains(t, h.answerQuestion("What is dev url?").Answer, "dev.google.com", "initial answer")

	h.updateURLs("dev url: prod.google.com\n")

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		updated := h.answerQuestion("What is dev url?")
		if strings.Contains(updated.Answer, "prod.google.com") {
			cancel()
			<-done
			return
		}
		time.Sleep(50 * time.Millisecond)
	}

	cancel()
	<-done
	t.Fatal("reloaded answer not observed before timeout")
}

func TestIntegrationWatcherIgnoresUnconfiguredFileChanges(t *testing.T) {
	if testing.Short() {
		t.Skip("filesystem watcher integration is slow")
	}

	h := newServerHarness(t, harnessOptions{refreshSeconds: 3600})
	defer h.close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = h.watcher.Run(ctx) }()

	otherPath := h.dir + "/other.md"
	writeFile(t, otherPath, "dev url: other.example.com\n")

	time.Sleep(100 * time.Millisecond)

	answer := h.answerQuestion("What is dev url?")
	assertContains(t, answer.Answer, "dev.google.com", "answer")
}
