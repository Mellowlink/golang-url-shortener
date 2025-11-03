package service

import (
	"sync"
	"fmt"
)

type IDGenerator struct {
	currentID int64
	mu sync.Mutex
}

// initialize with a starting ID, eg. 1000 to avoid collisions with short IDs that are already in use
func NewIDGenerator(startID int64) *IDGenerator {
	return &IDGenerator{
		currentID: startID,
	}
}

func (g *IDGenerator) GenerateNextID() string {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.currentID++

	// In a real case, I'd use Base62 encoding here
	return fmt.Sprintf("%d", g.currentID)
}