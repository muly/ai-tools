package watcher

import "log/slog"

// SlogAdapter bridges watcher.Logger to slog.
type SlogAdapter struct {
	Logger *slog.Logger
}

// Info logs an informational watcher message.
func (l SlogAdapter) Info(msg string, args ...any) {
	if l.Logger != nil {
		l.Logger.Info(msg, args...)
	}
}

// Error logs a watcher error.
func (l SlogAdapter) Error(msg string, args ...any) {
	if l.Logger != nil {
		l.Logger.Error(msg, args...)
	}
}
