package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"git.platform.alem.school/amibragim/hot-coffee/internal/handler"
	"git.platform.alem.school/amibragim/hot-coffee/internal/utils"
)

func main() {
	port, dir, help, err := handler.ProcessFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error processing flags: %s\n", err)
		utils.PrintUsage()
		os.Exit(1)
	}

	if help {
		utils.PrintUsage()
		os.Exit(0)
	}

	logger := utils.InitializeLogger()
	logger.Info("Starting Hot-Coffee server", "port", port, "data_dir", dir)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	fmt.Printf("Server is running on port: %v\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Error: Server encountered an issue: %v\n", err)
	}
}
