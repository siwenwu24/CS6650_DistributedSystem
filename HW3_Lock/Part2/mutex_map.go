package main

import (
	"fmt"
	"sync"
	"time"
)

type SafeMap struct {
	mu sync.Mutex
	m  map[int]int
}

func (s *SafeMap) Set(key int, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
}

func main() {
	safeMap := SafeMap{
		m: make(map[int]int),
	}

	var wg sync.WaitGroup
	start := time.Now()

	for g := 0; g < 50; g++ {
		wg.Add(1)

		go func(g int) {
			defer wg.Done()

			for i := 0; i < 1000; i++ {
				key := g*1000 + i
				safeMap.Set(key, i)
			}
		}(g)
	}

	wg.Wait()

	elapsed := time.Since(start)

	fmt.Println("map length:", len(safeMap.m))
	fmt.Println("time taken:", elapsed)
}
