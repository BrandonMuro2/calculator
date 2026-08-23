package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/BrandonMuro2/calculator/backend/internal/httpapi"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var handler http.Handler = httpapi.NewHandler()
	if frontendDir := os.Getenv("FRONTEND_DIR"); frontendDir != "" {
		mux := http.NewServeMux()
		mux.Handle("/api/", handler)
		mux.Handle("/health", handler)
		mux.Handle("/", http.FileServer(http.Dir(frontendDir)))
		handler = mux
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("calculator API listening on http://localhost:%s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
