package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Mellowlink/url-shortener/internal/models"
)

type Handler struct {
	Storage models.Storage
	// TODO: add other dependencies here, logger, rate limiter, etc.
}

// POST: /api/v1/url
// Request body: JSON { "long_url": "https://www.example.com" }
// Response: JSON { "short_id": "testID123" }
func (h *Handler) CreateURL(w http.ResponseWriter, r *http.Request){
	// Temporary: simulate successful creation, real case would have us decoding the request body here

	shortID := "testID123"
	longURL := "https://www.example.com"

	u := models.URLMap{
		ShortID: shortID,
		LongURL: longURL,
		CreatedAt: time.Now().UTC(),
	}

	err := h.Storage.Save(u)
	if err != nil {
		http.Error(w, "Failed to save URL", http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "URL created successfully: %s -> %s", shortID, longURL)
}

func (h *Handler) RedirectURL(w http.ResponseWriter, r *http.Request){
	// in a real case, we grab the short ID from the mux.Vars
	// here, simulate successful retrieval
	shortID := "testID123"

	u, err := h.Storage.Load(shortID)
	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	// simulation of redirect
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Redirecting to: %s", u.LongURL)
}