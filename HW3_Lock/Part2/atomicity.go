package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	// atomic counter
	var ops atomic.Uint64

	var wg sync.WaitGroup

	// start 50 goroutines
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				ops.Add(1)
			}
		}()
	}

	// wait for all goroutines
	wg.Wait()

	fmt.Println("ops:", ops.Load())
}
