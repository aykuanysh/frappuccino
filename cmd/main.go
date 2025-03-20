package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"git.platform.alem.school/amibragim/hot-coffee/internal/handler"
	"git.platform.alem.school/amibragim/hot-coffee/internal/utils"
)

func main() {
	port, dir, help, err := handler.ProcessFlags()
	if err != nil {
		slog.Error("Error: " + err.Error())
		utils.PrintUsage()
		os.Exit(1)
	}

	if help {
		utils.PrintUsage()
		os.Exit(0)
	}

	utils.CreateDir(dir)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	fmt.Printf("Server is running on port: %v\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Error: Server encountered an issue: %v\n", err)
	}
}
