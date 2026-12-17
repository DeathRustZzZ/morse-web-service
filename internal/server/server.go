package server

import (
	"net/http"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Run связывает маршруты с обработчиками и запускает HTTP-сервер.
func Run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handlers.Index)
	mux.HandleFunc("POST /upload", handlers.Upload)
	return http.ListenAndServe(":8080", mux)
}
