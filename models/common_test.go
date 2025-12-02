package models

import (
	"sync"
	"testing"
)

// TestGetID verifies that GetID returns incrementing values on sequential calls.
// This test uses table-driven approach to test multiple sequential call scenarios.
func TestGetID(t *testing.T) {
	tests := []struct {
		name      string
		callCount int
	}{
		{
			name:      "single call returns valid ID",
			callCount: 1,
		},
		{
			name:      "two sequential calls return different IDs",
			callCount: 2,
		},
		{
			name:      "five sequential calls return unique incrementing IDs",
			callCount: 5,
		},
		{
			name:      "ten sequential calls return unique incrementing IDs",
			callCount: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ids := make([]int32, tt.callCount)
			seen := make(map[int32]bool)

			// Collect IDs from sequential calls
			for i := 0; i < tt.callCount; i++ {
				ids[i] = GetID()
			}

			// Check for uniqueness
			for i, id := range ids {
				if seen[id] {
					t.Errorf("call %d: duplicate ID %d found, expected unique IDs", i, id)
				}
				seen[id] = true
			}

			// Check for incrementing behavior
			if tt.callCount > 1 {
				for i := 1; i < len(ids); i++ {
					if ids[i] <= ids[i-1] {
						t.Errorf("call %d: ID %d is not greater than previous ID %d, expected incrementing values",
							i, ids[i], ids[i-1])
					}
				}
			}
		})
	}
}

// TestGetID_Concurrency verifies that GetID is thread-safe and returns unique IDs
// when called from multiple goroutines concurrently.
func TestGetID_Concurrency(t *testing.T) {
	tests := []struct {
		name            string
		goroutineCount  int
		callsPerRoutine int
	}{
		{
			name:            "10 goroutines with 10 calls each",
			goroutineCount:  10,
			callsPerRoutine: 10,
		},
		{
			name:            "50 goroutines with 20 calls each",
			goroutineCount:  50,
			callsPerRoutine: 20,
		},
		{
			name:            "100 goroutines with 100 calls each",
			goroutineCount:  100,
			callsPerRoutine: 100,
		},
		{
			name:            "high contention - 500 goroutines with 10 calls each",
			goroutineCount:  500,
			callsPerRoutine: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			totalCalls := tt.goroutineCount * tt.callsPerRoutine
			results := make(chan int32, totalCalls)
			var wg sync.WaitGroup

			// Launch goroutines
			for g := 0; g < tt.goroutineCount; g++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for c := 0; c < tt.callsPerRoutine; c++ {
						results <- GetID()
					}
				}()
			}

			// Wait for all goroutines to complete
			wg.Wait()
			close(results)

			// Collect all IDs
			ids := make([]int32, 0, totalCalls)
			for id := range results {
				ids = append(ids, id)
			}

			// Verify we got the expected number of IDs
			if len(ids) != totalCalls {
				t.Errorf("expected %d IDs, got %d", totalCalls, len(ids))
			}

			// Check for uniqueness using a map
			seen := make(map[int32]int) // map[id]count
			duplicates := 0

			for _, id := range ids {
				seen[id]++
				if seen[id] > 1 {
					duplicates++
				}
			}

			uniqueCount := len(seen)
			if uniqueCount != totalCalls {
				t.Errorf("expected %d unique IDs, got %d unique IDs (%d duplicates detected)",
					totalCalls, uniqueCount, duplicates)
			}

			// Report duplicate statistics for debugging
			if duplicates > 0 {
				t.Logf("Duplicate analysis: %d total calls, %d unique IDs, %d duplicate occurrences",
					totalCalls, uniqueCount, duplicates)

				// Find the most common duplicate for debugging
				maxCount := 0
				var mostCommonID int32
				for id, count := range seen {
					if count > maxCount {
						maxCount = count
						mostCommonID = id
					}
				}
				if maxCount > 1 {
					t.Logf("Most repeated ID: %d (appeared %d times)", mostCommonID, maxCount)
				}
			}
		})
	}
}

// TestGetID_SequentialAfterConcurrency verifies that GetID continues to work correctly
// after concurrent access, ensuring no corruption of internal state.
func TestGetID_SequentialAfterConcurrency(t *testing.T) {
	tests := []struct {
		name               string
		concurrentRoutines int
		concurrentCalls    int
		sequentialCalls    int
	}{
		{
			name:               "sequential calls after 10 concurrent routines",
			concurrentRoutines: 10,
			concurrentCalls:    10,
			sequentialCalls:    5,
		},
		{
			name:               "sequential calls after 100 concurrent routines",
			concurrentRoutines: 100,
			concurrentCalls:    50,
			sequentialCalls:    10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var wg sync.WaitGroup
			allIDs := make(map[int32]bool)
			var mu sync.Mutex

			// Phase 1: Concurrent calls
			for g := 0; g < tt.concurrentRoutines; g++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for c := 0; c < tt.concurrentCalls; c++ {
						id := GetID()
						mu.Lock()
						allIDs[id] = true
						mu.Unlock()
					}
				}()
			}
			wg.Wait()

			// Phase 2: Sequential calls after concurrent phase
			sequentialIDs := make([]int32, tt.sequentialCalls)
			for i := 0; i < tt.sequentialCalls; i++ {
				sequentialIDs[i] = GetID()
			}

			// Verify sequential IDs are unique and not duplicates of concurrent IDs
			for i, id := range sequentialIDs {
				if allIDs[id] {
					t.Errorf("sequential call %d: ID %d was already generated during concurrent phase", i, id)
				}
				allIDs[id] = true
			}

			// Verify sequential IDs are incrementing
			for i := 1; i < len(sequentialIDs); i++ {
				if sequentialIDs[i] <= sequentialIDs[i-1] {
					t.Errorf("sequential call %d: ID %d is not greater than previous ID %d",
						i, sequentialIDs[i], sequentialIDs[i-1])
				}
			}
		})
	}
}

// TestGetID_ReturnType verifies that GetID returns the correct type.
func TestGetID_ReturnType(t *testing.T) {
	tests := []struct {
		name string
	}{
		{name: "returns int32 type"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetID()
			// Type assertion happens at compile time, but we can verify it's a valid int32
			if result < 0 {
				// This is just to use the variable; the real test is compile-time type checking
				t.Logf("Got negative ID: %d (may indicate overflow)", result)
			}
		})
	}
}

// TestGetID_NoRaceCondition is designed to be run with -race flag
// to detect any data races in the GetID implementation.
func TestGetID_NoRaceCondition(t *testing.T) {
	tests := []struct {
		name       string
		goroutines int
		iterations int
	}{
		{
			name:       "race detection with 50 goroutines",
			goroutines: 50,
			iterations: 100,
		},
		{
			name:       "race detection with 200 goroutines",
			goroutines: 200,
			iterations: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var wg sync.WaitGroup
			start := make(chan struct{})

			for g := 0; g < tt.goroutines; g++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start // Wait for signal to start simultaneously
					for i := 0; i < tt.iterations; i++ {
						_ = GetID()
					}
				}()
			}

			// Signal all goroutines to start at the same time
			close(start)
			wg.Wait()

			// If we reach here without race detector complaints, the test passes
			// The actual race detection is done by the -race flag
		})
	}
}
