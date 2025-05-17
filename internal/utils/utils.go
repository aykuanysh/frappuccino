package utils

import (
	"log/slog"
	"os"
)

// InitializeLogger создает и настраивает логгер
func InitializeLogger() *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	logger.Info("Logger initialized")
	return logger
}
