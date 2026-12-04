package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	logger      *log.Logger
	ServerField *http.Server
}

func CreateServer(logger *log.Logger) *Server {
	r := http.NewServeMux()
	r.HandleFunc("GET /", handlers.ServerHtml)
	r.HandleFunc("POST /upload", handlers.UploadHandler)
	httpServer := http.Server{Addr: ":8080", Handler: r, ErrorLog: logger, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 15 * time.Second}
	server := Server{logger: logger, ServerField: &httpServer}
	return &server
}
