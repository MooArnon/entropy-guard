package utils

import (
	"os"
	"log/slog"
)

func GetLogger() *slog.Logger {
	handler := slog.NewJSONHandler(
		os.Stdout, 
		&slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	)

	logger := slog.New(handler)
	slog.SetDefault(logger)

	return logger
}