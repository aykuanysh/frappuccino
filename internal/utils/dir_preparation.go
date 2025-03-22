package utils

import (
	"errors"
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

// Sets up the data directory in the project root and creates empty JSON files if missing
func prepareDir(dirName string) error {
	// Get root of project relative to cmd/ directory
	rootPath, err := filepath.Abs(filepath.Join(".", ".."))
	if err != nil {
		return errors.New("failed to resolve project root: " + err.Error())
	}

	// Check for existence of such directory
	dataPath := filepath.Join(rootPath, dirName)
	_, err = os.Stat(dataPath)
	if err != nil {
		if os.IsNotExist(err) {
			slog.New(slog.NewJSONHandler(os.Stdout, nil)).Info("Creating directory: " + dirName)
		} else {
			return errors.New("failed to check directory status: " + err.Error()) // Handle unexpected errors
		}
	} else {
		// Remove directory if it already exists
		if err := os.RemoveAll(dataPath); err != nil {
			return errors.New("failed to remove old directory: " + err.Error())
		}
	}

	// Create the directory
	if err := os.Mkdir(dataPath, 0o766); err != nil {
		return errors.New("failed to create directory: " + err.Error())
	}

	// Create empty JSON files for keeping the records
	for _, name := range []string{"orders.json", "menu_items.json", "inventory.json"} {
		filePath := filepath.Join(dataPath, name)
		f, err := os.Create(filePath)
		if err != nil {
			return errors.New("failed to create file: " + err.Error())
		}

		if err := f.Close(); err != nil {
			return err
		}
	}

	return nil
}
