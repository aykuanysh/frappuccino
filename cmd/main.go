package main

import (
	"fmt"
	"net/http"
	"os"

	"frappuccino/internal/db"
	"frappuccino/internal/handler"
	"frappuccino/internal/utils"
)

func main() {
	logger := utils.InitializeLogger()

	// Обработка флагов (без --dir)
	port, help, err := utils.ProcessFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error processing flags: %v\n", err)
		utils.PrintUsage()
		os.Exit(1)
	}

	if help {
		utils.PrintUsage()
		os.Exit(0)
	}

	// Подключение к PostgreSQL
	conn, err := db.Connect()
	if err != nil {
		logger.Error("Database connection failed: " + err.Error())
		os.Exit(1)
	}
	defer conn.Close()

	// Регистрация маршрутов
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, conn)

	// Запуск сервера
	logger.Info("Starting frappuccino server", "port", port)
	logger.Info("Server is listening", "address", "http://localhost:"+port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		logger.Error("Server encountered an issue: " + err.Error())
	}
}
