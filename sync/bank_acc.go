package main

import (
	"fmt"
	"sync"
)

func main() {
	balance := 1000

	wg := sync.WaitGroup{}
	wg.Add(2)

	for i := 0; i < 2; i++ {
		go func() {
			wg.Done()
			balance = balance + 500
		}()
	}

	wg.Wait()
	fmt.Println(balance)
}
