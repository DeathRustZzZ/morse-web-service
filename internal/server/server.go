package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	logger     *log.Logger
	httpServer *http.Server
}

// New настраивает маршруты и таймауты HTTP-сервера.
func New(logger *log.Logger) *Server {
	handler := handlers.Handler{Logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handler.Index)
	mux.HandleFunc("POST /upload", handler.Upload)

	return &Server{
		logger: logger,
		httpServer: &http.Server{
			Addr:         ":8080",
			Handler:      mux,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
}

func (s *Server) Run() error {
	s.logger.Printf("Запуск HTTP-сервера на %s", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}
