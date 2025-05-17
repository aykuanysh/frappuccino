package main

import (
	"frappuccino/internal/configs"
	"frappuccino/internal/server"
	"log/slog"
)

func main() {
	config := configs.NewConfig()
	s := server.Newserver(config)

	slog.Info("server is running", "port", config.ServerConfigs.Port)
	if err := s.Run(); err != nil {
		slog.Error("error to run server", "error", err.Error())
	}
}
