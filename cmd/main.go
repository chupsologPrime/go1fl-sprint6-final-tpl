package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stderr, "server: ", log.LstdFlags)
	newServer := server.CreateServer(logger)
	err := newServer.ServerField.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
