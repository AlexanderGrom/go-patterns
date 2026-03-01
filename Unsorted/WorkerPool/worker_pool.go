// Package workerpool provides an implementation of the Worker Pool pattern
// for concurrent task processing.
//
// In the following example, we are processing a large number of tasks
// concurrently using a fixed pool of workers. This approach allows us to
// control the degree of parallelism and prevent resource exhaustion.
//
// This usage example demonstrates:
//  1. Creating a pool with one worker per CPU core
//  2. Distributing 1000 tasks through a channel
//  3. Collecting results from all workers
//  4. Graceful shutdown using context
//
// The workers simulate work with a one-second delay and return the square
// of each input value. This example is meant to show the end result of how
// the tasks are distributed and results are collected.
package workerpool

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// WorkerPool demonstrates a basic worker pool implementation.
// It creates a pool of workers, distributes 1000 tasks, and collects results.
//
// The function uses:
//   - context.WithCancel for graceful shutdown
//   - tasks channel for distributing work
//   - results channel for collecting output
//   - sync.WaitGroup for coordinating worker completion
func WorkerPool() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tasks := make(chan int)
	results := make(chan int)
	wg := &sync.WaitGroup{}

	// Start workers (one per CPU core)
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(ctx, workerID, tasks, results)
		}(i)
	}

	// Send tasks (producer)
	go func() {
		defer close(tasks)
		for i := 0; i < 1000; i++ {
			tasks <- i
		}
	}()

	// Close results when all workers are done (collector coordinator)
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect and print results (consumer)
	for result := range results {
		fmt.Printf("Result: %d\n", result)
	}
}

// worker processes tasks from tasks channel and sends results to results channel.
// It runs until context is cancelled or tasks channel is closed.
//
// Each worker:
//   - Receives a task from the tasks channel
//   - Simulates work with a one-second delay
//   - Sends the result (input squared) to the results channel
//   - Exits when context is done or tasks channel is closed
//
// The worker ID is used only for logging to demonstrate distribution.
func worker(ctx context.Context, id int, tasks <-chan int, results chan<- int) {
	for {
		select {
		case <-ctx.Done():
			// Context cancelled - shut down gracefully
			return
		case val, ok := <-tasks:
			if !ok {
				// Tasks channel closed - no more work
				return
			}
			fmt.Printf("Worker %d received %d\n", id, val)
			time.Sleep(time.Second)
			results <- val * val
			fmt.Printf("Worker %d processed %d\n", id, val)
		}
	}
}
