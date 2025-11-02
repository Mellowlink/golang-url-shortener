package models

import "time"

// creates a single Short-to-Long URL mapping
type URLMap struct {
	ShortID string `json:"short_id"`
	LongURL string `json:"long_url"`
	CreatedAt time.Time `json:"created_at"`
}

type Storage interface {
	Save(u URLMap) error // store new URL mapping
	Load(shortID string) (URLMap, error) // retrieve URL mapping by short ID
}