package main

import (
	"fmt"
	"sync"
)

type Scoreboard struct {
	mutex  sync.RWMutex
	scores map[string]int
}

func main() {
	wg1 := sync.WaitGroup{}

	score := Scoreboard{
		scores: make(map[string]int),
	}

	wg1.Add(7)

	for i := 0; i < 2; i++ {
		go func() {
			defer wg1.Done()
			score.UpdateScore("Alice", 10)
		}()
	}

	for i := 0; i < 5; i++ {
		go func() {
			defer wg1.Done()
			score.GetScore("Alice")
		}()
	}

	wg1.Wait()
	fmt.Println(score.scores)
}

func (s *Scoreboard) GetScore(name string) int {
	fmt.Printf("Getting score for %s\n", name)
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.scores[name]
}

func (s *Scoreboard) UpdateScore(name string, score int) {
	fmt.Printf("Updating score for %s to %d\n", name, score)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.scores[name] = score
}
