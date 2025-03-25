package utils

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Validate the directory name
func isValidDirectoryName(name string) (bool, error) {
	reservedNames := map[string]bool{
		"cmd":                              true,
		"internal":                         true,
		"models":                           true,
		".gitignore":                       true,
		"go.mod":                           true,
		"LICENSE":                          true,
		"README.md":                        true,
		filepath.Join("cmd", "hot-coffee"): true,
	}

	// Check if the directory name is reserved
	if reservedNames[name] {
		return false, errors.New("the chosen directory name is reserved and cannot be used")
	}

	// Ensure the directory name is not empty or just spaces
	if strings.TrimSpace(name) == "" {
		return false, errors.New("the directory name cannot be empty or contain only whitespace characters")
	}

	// Ensure the directory name is not an IP address
	if net.ParseIP(name) != nil {
		return false, errors.New("directory name must not be formatted as an IP address")
	}

	// Ensure that the directory path is absolute
	if filepath.IsAbs(name) || filepath.Clean(name) != name {
		return false, errors.New("invalid directory path. Make sure that the directory path is absolute")
	}

	// Validate characters (only allow letters, numbers, underscores, dashes)
	validDirPattern := regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	if !validDirPattern.MatchString(name) {
		return false, errors.New("directory name can only contain letters, numbers, periods, underscores and hyphens")
	}

	return true, nil
}

func prepareDir(dirName string) error {
	// Get path to executable (inside cmd/)
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Go one level up from cmd/ to project root
	projectRoot := filepath.Dir(filepath.Dir(exePath))
	dataPath := filepath.Join(projectRoot, dirName)

	// If directory exists — remove it
	if _, err := os.Stat(dataPath); err == nil {
		if err := os.RemoveAll(dataPath); err != nil {
			return fmt.Errorf("failed to remove old directory: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to check directory status: %w", err)
	}

	// Create new data directory
	if err := os.MkdirAll(dataPath, 0o766); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create valid empty JSON files with []
	for _, fileName := range []string{"orders.json", "menu_items.json", "inventory.json"} {
		filePath := filepath.Join(dataPath, fileName)
		if err := os.WriteFile(filePath, []byte("[]"), 0o644); err != nil {
			return fmt.Errorf("failed to initialize file %s: %w", fileName, err)
		}
	}

	slog.Info("Data directory and files initialized", "path", dataPath)
	return nil
}
