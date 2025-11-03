package service_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Mellowlink/url-shortener/internal/service"
)

const concurrentCalls = 1000

func TestIDGenerator_Concurrency(t *testing.T){
	const startID = 1000
	generator := service.NewIDGenerator(startID)

	var wg sync.WaitGroup // WaitGroup to manage coroutines

	var mu sync.Mutex // used here to protect the test-local 'results' map

	results := make(map[string]struct{}) // empty struct for zero memory usage, we only care about the uniqueness of thekeys

	for i := 0; i < concurrentCalls; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done() // when goroutine finishes, decrement
		
			id := generator.GenerateNextID()

			mu.Lock()

			if _, exists := results[id]; exists {
				t.Errorf("CONCURRENCY FAILED: Found duplicate ID: %s", id)
			}
			results[id] = struct{}{} // reminder: {}{} refers to type:value pair of empty struct and empty value

			if len(id) == 0 {
				t.Errorf("Generated an empty ID string")
			}
			mu.Unlock()
			}()
	}

	wg.Wait()

	expectedTotalIDs := concurrentCalls

	if len(results) != expectedTotalIDs {
		t.Errorf ("CONCURRENCY FAILED: Expected %d unique IDs, but found %d. Lost updates occurred.", expectedTotalIDs, len(results))
	} else {
		fmt.Printf("Successfully generated %d unique IDs using Mutex", expectedTotalIDs)
	}
}

