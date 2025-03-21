package utils

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
)

// Prints the usage function
func PrintUsage() {
	fmt.Println(`Coffee Shop Management System

Usage:
  hot-coffee [--port <N>] [--dir <S>] 
  hot-coffee --help

Options:
  --help       Show this screen.
  --port N     Port number.
  --dir S      Path to the data directory.`)
}

// Validate the port number
func IsValidPort(portFlag string) (bool, error) {
	port, err := strconv.Atoi(portFlag)
	if err != nil || port < 0 || port > 65535 {
		return false, fmt.Errorf("invalid port number %v. Choose a value between 1024 and 65535", port)
	}

	if port < 1024 {
		return false, fmt.Errorf("port %v is restricted. Choose a port above 1024", port)
	}

	return true, nil
}

// Create and initialize the logger
func InitializeLogger() *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	slog.SetDefault(logger)

	logger.Info("Logger initialized")

	return logger
}
