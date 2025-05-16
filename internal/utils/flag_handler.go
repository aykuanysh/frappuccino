package utils

import (
	"errors"
	"flag"
	"os"
)

// Обработка и валидация только порта и флага помощи
func ProcessFlags() (string, bool, error) {
	portFlag := flag.String("port", "8080", "Port number")
	helpFlag := flag.Bool("help", false, "Displays help message")

	flag.Usage = func() {
		PrintUsage()
		os.Exit(1)
	}

	flag.Parse()

	if len(flag.Args()) != 0 {
		return "", false, errors.New("unexpected arguments detected. Make sure you follow the format")
	}

	if *helpFlag {
		if len(os.Args) != 2 {
			return "", false, errors.New("the --help flag must be used alone")
		}
		return "", true, nil
	}

	if isValid, err := isValidPort(*portFlag); !isValid {
		return "", false, err
	}

	return *portFlag, false, nil
}
