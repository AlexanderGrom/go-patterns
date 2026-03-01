package workerpool

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestWorkerPool(t *testing.T) {
	// Create context with timeout to prevent hanging tests
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tasks := make(chan int, 10)
	results := make(chan int, 10)
	wg := &sync.WaitGroup{}

	// Start 2 workers for the test
	numWorkers := 2
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(ctx, workerID, tasks, results)
		}(i)
	}

	// Send 5 tasks
	go func() {
		for i := 1; i <= 5; i++ {
			tasks <- i
		}
		close(tasks)
	}()

	// Wait for workers to finish in a separate goroutine
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	received := make(map[int]bool)
	for result := range results {
		received[result] = true
	}

	// Verify we received all squares of numbers 1 through 5
	expected := map[int]bool{
		1:  true, // 1*1
		4:  true, // 2*2
		9:  true, // 3*3
		16: true, // 4*4
		25: true, // 5*5
	}

	for exp := range expected {
		if !received[exp] {
			t.Errorf("Expected result %d not found in results", exp)
		}
	}

	if len(received) != len(expected) {
		t.Errorf("Expected %d results, got %d", len(expected), len(received))
	}
}

func TestWorkerPoolCancellation(t *testing.T) {
	// Context is cancelled immediately
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel before starting

	tasks := make(chan int, 10)
	wg := &sync.WaitGroup{}

	workerStarted := make(chan bool)
	workerDone := make(chan bool)

	// Start one worker
	wg.Add(1)
	go func() {
		workerStarted <- true
		defer func() {
			wg.Done()
			workerDone <- true
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-tasks:
				if !ok {
					return
				}
				// Should never reach here as context is already cancelled
				t.Error("Worker received task after cancellation")
			}
		}
	}()

	<-workerStarted // Wait for worker to start

	// Try to send a task
	select {
	case tasks <- 42:
		// If sent, give some time for processing
		time.Sleep(10 * time.Millisecond)
	default:
		// Channel might be closed
	}

	close(tasks)
	wg.Wait()

	// Verify worker exited
	select {
	case <-workerDone:
		// Good, worker exited
	case <-time.After(time.Second):
		t.Error("Worker did not exit after cancellation")
	}
}

func TestWorkerPoolClosedTasks(t *testing.T) {
	ctx := context.Background()
	tasks := make(chan int)
	results := make(chan int, 5)
	wg := &sync.WaitGroup{}

	// Start worker
	wg.Add(1)
	go func() {
		defer wg.Done()
		worker(ctx, 1, tasks, results)
	}()

	// Send one task and close
	go func() {
		tasks <- 7
		close(tasks)
	}()

	// Wait for result
	select {
	case res := <-results:
		if res != 49 { // 7*7
			t.Errorf("Expected 49, got %d", res)
		}
	case <-time.After(2 * time.Second):
		t.Error("Timeout waiting for result")
	}

	wg.Wait()
}

func TestWorkerPoolManyTasks(t *testing.T) {
	ctx := context.Background()
	tasks := make(chan int, 100)
	results := make(chan int, 100)
	wg := &sync.WaitGroup{}

	// Start 4 workers
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			worker(ctx, id, tasks, results)
		}(i)
	}

	// Send 20 tasks
	go func() {
		for i := 0; i < 20; i++ {
			tasks <- i
		}
		close(tasks)
	}()

	// Close results after all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Count results
	count := 0
	for range results {
		count++
	}

	if count != 20 {
		t.Errorf("Expected 20 results, got %d", count)
	}
}
