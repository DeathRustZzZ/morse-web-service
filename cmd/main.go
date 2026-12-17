package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.Default()
	srv := server.New(logger)
	if err := srv.Run(); err != nil {
		logger.Fatal(err)
	}
}
