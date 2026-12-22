package logger

import (
	"context"
	"log/slog"
	"os"
)

var Log *slog.Logger

func Init() {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	// Use JSON format for structured logging
	handler := slog.NewJSONHandler(os.Stdout, opts)
	Log = slog.New(handler)
	slog.SetDefault(Log)
}

func Info(msg string, args ...any) {
	Log.Info(msg, args...)
}

func Error(msg string, err error, args ...any) {
	if err != nil {
		args = append(args, slog.String("error", err.Error()))
	}
	Log.Error(msg, args...)
}

func Warn(msg string, args ...any) {
	Log.Warn(msg, args...)
}

func Debug(msg string, args ...any) {
	Log.Debug(msg, args...)
}

func WithTenant(ctx context.Context) *slog.Logger {
	if tenantID, ok := ctx.Value("tenant_id").(string); ok {
		return Log.With(slog.String("tenant_id", tenantID))
	}
	return Log
}
