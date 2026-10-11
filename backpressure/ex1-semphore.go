package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	maxConcurrent := 3
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

spawnLoop:
	for i := 1; i <= 8; i++ {

		select {
		case <-ctx.Done():
			fmt.Println("Context canceled, stopping task creation.")
			break spawnLoop
		case sem <- struct{}{}:
			// Acquire a semaphore slot
		}

		wg.Add(1)
		go worker(ctx, i, sem, &wg)
	}

	wg.Wait()
}

func worker(ctx context.Context, id int, sem chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() { <-sem }() // Release semaphore when done

	fmt.Printf("[Task] - Started %d\n", id)
	time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)
	fmt.Printf("[Task] - Finished %d\n", id)
}
