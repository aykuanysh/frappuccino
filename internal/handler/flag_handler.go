package handler

import (
	"errors"
	"flag"
	"os"

	"git.platform.alem.school/amibragim/hot-coffee/internal/utils"
)

// Process, validate and return the flag values
func ProcessFlags() (string, string, bool, error) {
	portFlag := flag.String("port", "8080", "Port number")
	dirFlag := flag.String("dir", "data", "Path to the directory")
	helpFlag := flag.Bool("help", false, "Displays help message")
	flag.Parse()

	flag.Usage = func() {
		utils.PrintUsage()
		os.Exit(1)
	}

	if len(flag.Args()) != 0 {
		return "", "", false, errors.New("unexpected arguments detected. Make sure you follow the format")
	}

	if *helpFlag {
		if len(os.Args) != 2 {
			return "", "", false, errors.New("the --help flag must be used alone")
		}
		return "", "", true, nil
	}

	if isValid, err := utils.IsValidPort(*portFlag); !isValid {
		return "", "", false, err
	}

	if isValid, err := utils.IsValidDirectoryName(*dirFlag); !isValid {
		return "", "", false, err
	}

	if err := utils.PrepareDir(*dirFlag); err != nil {
		return "", "", false, err
	}

	return *portFlag, *dirFlag, *helpFlag, nil
}
