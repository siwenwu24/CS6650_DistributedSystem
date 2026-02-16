package main

import (
	"fmt"
	"sync"
)

func main() {
	// 1. Create a plain map
	m := make(map[int]int)

	// 2. Create a WaitGroup to wait for all goroutines to complete
	var wg sync.WaitGroup

	// 3. Launch 50 goroutines
	for g := 0; g < 50; g++ {
		wg.Add(1) // Tell WaitGroup: I'm starting a goroutine

		// 4. Start a goroutine
		go func(g int) { // Note: Must pass parameter g to avoid closure issues
			defer wg.Done() // Notify WaitGroup when goroutine finishes

			// 5. Each goroutine writes 1000 times
			for i := 0; i < 1000; i++ {
				key := g*1000 + i // Calculate unique key
				m[key] = i        // Write to map PROBLEM HERE!
			}
		}(g) // Pass g as argument
	}

	// 6. Wait for all goroutines to complete
	wg.Wait()

	// 7. Print the map's length
	fmt.Println("map length:", len(m))
}
