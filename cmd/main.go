package main

import (
	"log"
	"net/http"

	"github.com/Mellowlink/url-shortener/internal/api"
	"github.com/Mellowlink/url-shortener/internal/storage"
	"github.com/Mellowlink/url-shortener/internal/service"

	"github.com/gorilla/mux"
)

func main() {
    // in-memory mock storage for testing
	mockStorage := storage.NewInMemoryStore()
	idGenerator := service.NewIDGenerator(1000)

	// create handler with mock storage
	h := &api.Handler{
		Storage: mockStorage,
		IDGenerator: idGenerator,
	}

	// set up routes
	r := mux.NewRouter()
	r.HandleFunc("/v1/url", h.CreateURL).Methods("POST")
	r.HandleFunc("/{shortID}", h.RedirectURL).Methods("GET")

	port := "8080" // TODO: make this configurable
	log.Printf("Starting server on %s", port)
	log.Fatal(http.ListenAndServe(":" + port, r))
}