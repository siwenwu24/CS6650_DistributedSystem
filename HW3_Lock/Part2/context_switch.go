package main

import (
	"fmt"
	"runtime"
	"time"
)

const N = 100_000_000

func runPingPong() time.Duration {
	ch := make(chan struct{})

	start := time.Now()

	go func() {
		for i := 0; i < N; i++ {
			<-ch
			ch <- struct{}{}
		}
	}()

	go func() {
		for i := 0; i < N; i++ {
			ch <- struct{}{}
			<-ch
		}
	}()

	<-ch

	return time.Since(start)
}

func main() {
	runtime.GOMAXPROCS(1)
	t1 := runPingPong()

	avg1 := t1 / (2 * N)

	fmt.Println("GOMAXPROCS=1")
	fmt.Println("Total time:", t1)
	fmt.Println("Avg switch:", avg1)

	runtime.GOMAXPROCS(runtime.NumCPU())
	t2 := runPingPong()

	avg2 := t2 / (2 * N)

	fmt.Println("\nGOMAXPROCS=NumCPU")
	fmt.Println("Total time:", t2)
	fmt.Println("Avg switch:", avg2)
}
