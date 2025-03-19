package utils

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
)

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

// Validate the directory name
func IsValidDirectoryName(name string) (bool, error) {
	reservedNames := map[string]bool{
		"cmd":        true,
		"internal":   true,
		"models":     true,
		".gitignore": true,
		"go.mod":     true,
		"LICENSE":    true,
		"README.md":  true,
		"hot-coffee": true,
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

	// Validate characters (only allow letters, numbers, underscores, dashes)
	validDirPattern := regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	if !validDirPattern.MatchString(name) {
		return false, errors.New("directory name can only contain letters, numbers, periods, underscores and hyphens")
	}

	return true, nil
}

// Create a new empty directory with a given name
func CreateDir(dirFlag string) {
	// Check if the directory exists
	_, err := os.Stat(dirFlag)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("Directory `%v` does not exist. Creating a new directory `%v`\n", dirFlag, dirFlag)
		} else {
			log.Fatalf("Error: failed to check directory status: %v", err) // Handle unexpected errors
		}
	} else {
		// Remove directory if it already exists
		if err := os.RemoveAll(dirFlag); err != nil {
			log.Fatalf("Error: failed to remove existing directory: %v", err)
		}
	}

	// Create the directory
	if err := os.Mkdir(dirFlag, 0o766); err != nil {
		log.Fatalf("Error: failed to create directory: %v", err)
	}
}
