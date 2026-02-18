package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Log    *log.Logger
	Server *http.Server
}

func CreateServer(logs *log.Logger) *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.Root(w, r, logs)
	})
	mux.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		handlers.Upload(w, r, logs)
	})

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logs,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		Log:    logs,
		Server: server,
	}
}
