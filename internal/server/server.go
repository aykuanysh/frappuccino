package server

import (
	"database/sql"
	"frappuccino/internal/configs"
	"frappuccino/internal/db"
	"frappuccino/internal/handler"
	"log/slog"
	"net/http"
	"os"
)

type Server struct {
	port string
	mux  *http.ServeMux
	db   *sql.DB
}

func Newserver(cfg *configs.Config) *Server {
	conn, err := db.Connect()
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, conn)

	return &Server{
		port: cfg.ServerConfigs.Port,
		mux:  mux,
		db:   conn,
	}
}

func (s *Server) Run() error {
	slog.Info("Starting server on port", "port", s.port)
	return http.ListenAndServe(":"+s.port, s.mux)
}
