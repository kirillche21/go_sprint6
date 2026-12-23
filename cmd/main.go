package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stdout, "my-server: ", log.LstdFlags)

	s := server.NewRouter(logger)

	logger.Printf("Starting server on %s", s.HTTP.Addr)
	if err := s.HTTP.ListenAndServe(); err != nil {
		logger.Fatalf("Server failed to start: %v", err)
	}
}
