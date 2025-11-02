package storage

import (
	"errors"
	"sync"
	"github.com/Mellowlink/url-shortener/internal/models"
)

type InMemoryStore struct {
	// reminder: RWMutex allows multiple readers or a single writer
	mu sync.RWMutex
	store map[string]models.URLMap // mapping shortID to URLMap object
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		store: make(map[string]models.URLMap),
	}
}

func (s *InMemoryStore) Save(u models.URLMap) error {
	s.mu.Lock()
	defer s.mu.Unlock() // unlock after saving or after this functions exits for any other reason

	/*
	I've added this description as a reminder for myself:

	The first return value, which is the actual value associated with the key u.ShortID, is assigned to the blank identifier (_). 
	The blank identifier tells the Go compiler to discard this value, as it is not needed by the program logic, 
	thus avoiding an "unused variable" error.
	The second return value, assigned to the boolean variable exists, 
	will be true if the key u.ShortID is found in the s.store map, and false otherwise.
	exists: This is the condition for the if statement. The if statement evaluates the boolean variable exists.
	*/
	if _, exists := s.store[u.ShortID]; exists {
		return errors.New("short ID already exists") //this should never happen in a real app
	}

	s.store[u.ShortID] = u
	return nil
}

func (s *InMemoryStore) Load(shortID string) (models.URLMap, error) {
	s.mu.RLock() //Read lock because there is no writing in the Load function
	defer s.mu.RUnlock() //unlock after loading or after this functions exits for any other reason

	u, ok := s.store[shortID]
	if !ok {
		return models.URLMap{}, errors.New("short ID not found in store")
	}
	return u, nil
}