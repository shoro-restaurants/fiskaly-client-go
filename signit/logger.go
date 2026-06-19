package signit

import (
	"context"
	"log/slog"
)

// Logger is the SDK's pluggable logging interface. It is deliberately minimal
// and structured (message + alternating key/value pairs) so it can be backed by
// any logging library — slog, zap, logr, zerolog — without this module taking a
// dependency on one. The default is [NopLogger].
//
// Implementations must be safe for concurrent use and must never panic on an
// odd number of keysAndValues; treat a dangling key as having a nil value.
type Logger interface {
	Debug(ctx context.Context, msg string, keysAndValues ...any)
	Info(ctx context.Context, msg string, keysAndValues ...any)
	Warn(ctx context.Context, msg string, keysAndValues ...any)
	Error(ctx context.Context, msg string, keysAndValues ...any)
}

// NopLogger is a [Logger] that discards everything. It is the default.
type NopLogger struct{}

// Debug implements [Logger] and discards the call.
func (NopLogger) Debug(context.Context, string, ...any) {}

// Info implements [Logger] and discards the call.
func (NopLogger) Info(context.Context, string, ...any) {}

// Warn implements [Logger] and discards the call.
func (NopLogger) Warn(context.Context, string, ...any) {}

// Error implements [Logger] and discards the call.
func (NopLogger) Error(context.Context, string, ...any) {}

// slogLogger adapts a *slog.Logger to [Logger].
type slogLogger struct{ l *slog.Logger }

// NewSlogLogger adapts a *slog.Logger to the SDK [Logger] interface. A nil
// argument falls back to slog.Default.
func NewSlogLogger(l *slog.Logger) Logger {
	if l == nil {
		l = slog.Default()
	}
	return slogLogger{l: l}
}

func (s slogLogger) Debug(ctx context.Context, msg string, kv ...any) {
	s.l.DebugContext(ctx, msg, kv...)
}

func (s slogLogger) Info(ctx context.Context, msg string, kv ...any) {
	s.l.InfoContext(ctx, msg, kv...)
}

func (s slogLogger) Warn(ctx context.Context, msg string, kv ...any) {
	s.l.WarnContext(ctx, msg, kv...)
}

func (s slogLogger) Error(ctx context.Context, msg string, kv ...any) {
	s.l.ErrorContext(ctx, msg, kv...)
}
