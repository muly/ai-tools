// Package bootstrap wires the initial document index at startup.
package bootstrap

import (
	"context"
	"errors"
	"fmt"

	"github.com/rnk/ai-tools/internal/config"
	"github.com/rnk/ai-tools/internal/index"
	"github.com/rnk/ai-tools/internal/loader"
)

// Logger records bootstrap activity.
type Logger interface {
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
}

// Index loads configured documents and populates the store.
func Index(
	ctx context.Context,
	logger Logger,
	documentLoader loader.Loader,
	store index.Store,
	cfg config.Config,
) error {
	result, err := documentLoader.Load(ctx, cfg)
	if err != nil {
		return fmt.Errorf("bootstrap load: %w", err)
	}

	store.Reload(result.Documents)
	for _, loadErr := range result.Errors {
		if logger != nil {
			logger.Warn("bootstrap document load failed",
				"path", loadErr.Path,
				"error", loadErr.Err,
			)
		}
	}

	if store.Len() == 0 {
		return errors.New("bootstrap load: no documents indexed")
	}

	if logger != nil {
		logger.Info("index bootstrapped", "documents", store.Len())
	}
	return nil
}
