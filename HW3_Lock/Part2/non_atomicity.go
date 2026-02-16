package main

import (
	"fmt"
	"sync"
)

func main() {
	// atomic counter
	var ops int64

	var wg sync.WaitGroup

	// start 50 goroutines
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				ops++
			}
		}()
	}

	// wait for all goroutines
	wg.Wait()

	fmt.Println("ops:", ops)
}
