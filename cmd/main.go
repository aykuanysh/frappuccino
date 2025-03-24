package main

import (
	"fmt"
	"net/http"
	"os"

	"git.platform.alem.school/amibragim/hot-coffee/internal/handler"
	"git.platform.alem.school/amibragim/hot-coffee/internal/utils"
)

func main() {
	logger := utils.InitializeLogger()

	port, dir, help, err := utils.ProcessFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error processing flags: %v\n", err)
		utils.PrintUsage()
		os.Exit(1)
	}

	if help {
		utils.PrintUsage()
		os.Exit(0)
	}

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, dir)

	logger.Info("Starting hot-coffee server", "port", port, "data_dir", dir)
	logger.Info("Server is listening", "address", "http://localhost:"+port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		logger.Error("Server encountered an issue: " + err.Error())
	}
}
