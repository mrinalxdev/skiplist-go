package skiplist

import (
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrencyStress(t *testing.T) {
	sl := NewSkipList()
	var wg sync.WaitGroup
	numGoroutines := 100
	opsPerGoroutine := 1000
	
	var inserts, searches, deletes atomic.Int64
	startTime := time.Now()

	// Worker function
	worker := func(id int) {
		defer wg.Done()
		rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
		
		for i := 0; i < opsPerGoroutine; i++ {
			op := rng.Intn(100)
			key := float64(rng.Intn(10000))
			
			if op < 50 { // 50% Inserts
				sl.Insert(key, fmt.Sprintf("value-%d-%d", id, i))
				inserts.Add(1)
			} else if op < 90 { // 40% Searches
				sl.Search(key)
				searches.Add(1)
			} else { // 10% Deletes
				sl.Delete(key)
				deletes.Add(1)
			}
		}
	}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go worker(i)
	}

	wg.Wait()
	duration := time.Since(startTime)
	totalOps := inserts.Load() + searches.Load() + deletes.Load()

	fmt.Printf("\n--- Stress Test Results ---\n")
	fmt.Printf("Total Operations: %d\n", totalOps)
	fmt.Printf("Duration: %v\n", duration)
	fmt.Printf("Throughput: %.2f ops/sec\n", float64(totalOps)/duration.Seconds())
	fmt.Printf("Inserts: %d, Searches: %d, Deletes: %d\n", inserts.Load(), searches.Load(), deletes.Load())
	
	if sl.header.forward[0] == nil && totalOps > 0 {
		t.Error("Skiplist appears empty after heavy load")
	}
}

func BenchmarkInsert(b *testing.B) {
	sl := NewSkipList()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Insert(float64(i), "value")
	}
}

func BenchmarkSearch(b *testing.B) {
	sl := NewSkipList()
	// Pre-fill
	for i := 0; i < 10000; i++ {
		sl.Insert(float64(i), "value")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Search(float64(i % 10000))
	}
}

func TestRaceDetection(t *testing.T) {
	sl := NewSkipList()
	var wg sync.WaitGroup
	
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			sl.Insert(float64(i), i)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			sl.Search(float64(i))
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			sl.Range(0, 1000, func(key float64, value any) {})
		}
	}()

	wg.Wait()
}