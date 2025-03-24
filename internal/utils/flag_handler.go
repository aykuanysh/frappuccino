package utils

import (
	"errors"
	"flag"
	"os"
)

// Process, validate and return the flag values
func ProcessFlags() (string, string, bool, error) {
	portFlag := flag.String("port", "8080", "Port number")
	dirFlag := flag.String("dir", "data", "Path to the directory")
	helpFlag := flag.Bool("help", false, "Displays help message")

	flag.Usage = func() {
		PrintUsage()
		os.Exit(1)
	}

	flag.Parse()

	if len(flag.Args()) != 0 {
		return "", "", false, errors.New("unexpected arguments detected. Make sure you follow the format")
	}

	if *helpFlag {
		if len(os.Args) != 2 {
			return "", "", false, errors.New("the --help flag must be used alone")
		}
		return "", "", true, nil
	}

	if isValid, err := isValidPort(*portFlag); !isValid {
		return "", "", false, err
	}

	if isValid, err := isValidDirectoryName(*dirFlag); !isValid {
		return "", "", false, err
	}

	if err := prepareDir(*dirFlag); err != nil {
		return "", "", false, err
	}

	return *portFlag, *dirFlag, *helpFlag, nil
}
