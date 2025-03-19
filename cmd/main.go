package main

import (
	"git.platform.alem.school/amibragim/hot-coffee/internal/handler"
	"git.platform.alem.school/amibragim/hot-coffee/internal/utils"
	"log/slog"
	"os"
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
}
