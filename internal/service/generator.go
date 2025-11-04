package service

import (
	"fmt"
)

type IDGenerator struct {
	requestChan chan struct{} 
	responseChan chan int64
}

// initialize with a starting ID, eg. 1000 to avoid collisions with short IDs that are already in use
func NewIDGenerator(startID int64) *IDGenerator {

	g:= &IDGenerator{
		requestChan:	make(chan struct{}),
		responseChan:	make(chan int64),
	}
	
	go g.sequenceManager(startID)

	return g
}

func (g *IDGenerator) GenerateNextID() string {
	g.requestChan <- struct{}{} // send empty signal to request channel


	newID := <-g.responseChan // wait for processing to finish and receive new ID

	// In a real case, I'd use Base62 encoding here
	return fmt.Sprintf("%d", newID)
}

func (g *IDGenerator) sequenceManager(currentID int64) {
	for {
		<-g.requestChan // blocks until a request is received on request channel

		currentID++

		// send back to response channel
		// this will block until the caller is ready to receive it
		g.responseChan <- currentID
	}
}