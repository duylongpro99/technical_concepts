package main

import (
	"fmt"
	"sync"
	"time"
)

// IdempotentService demonstrates idempotent operations
type IdempotentService struct {
	cache map[string]Result
	mutex sync.RWMutex
}

type Result struct {
	Value     string
	Timestamp time.Time
}

// NewIdempotentService creates a new service
func NewIdempotentService() *IdempotentService {
	return &IdempotentService{
		cache: make(map[string]Result),
	}
}

// ProcessRequest demonstrates idempotent operation
func (s *IdempotentService) ProcessRequest(key, data string) Result {
	s.mutex.RLock()
	if result, exists := s.cache[key]; exists {
		s.mutex.RUnlock()
		fmt.Printf("Returning cached result for key: %s\n", key)
		return result
	}
	s.mutex.RUnlock()

	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Double-check after acquiring write lock
	if result, exists := s.cache[key]; exists {
		fmt.Printf("Returning cached result for key: %s\n", key)
		return result
	}

	// Simulate processing
	fmt.Printf("Processing new request for key: %s\n", key)
	result := Result{
		Value:     fmt.Sprintf("Processed: %s", data),
		Timestamp: time.Now(),
	}

	s.cache[key] = result
	return result
}

func main() {
	service := NewIdempotentService()

	// Test idempotency
	key := "order-123"
	data := "laptop purchase"

	fmt.Println("=== Idempotency Demo ===")

	// First request
	result1 := service.ProcessRequest(key, data)
	fmt.Printf("Result 1: %s at %s\n\n", result1.Value, result1.Timestamp.Format("15:04:05"))

	// Duplicate request (should return cached result)
	result2 := service.ProcessRequest(key, data)
	fmt.Printf("Result 2: %s at %s\n\n", result2.Value, result2.Timestamp.Format("15:04:05"))

	// Verify same result
	fmt.Printf("Results identical: %t\n", result1.Value == result2.Value && result1.Timestamp.Equal(result2.Timestamp))
}