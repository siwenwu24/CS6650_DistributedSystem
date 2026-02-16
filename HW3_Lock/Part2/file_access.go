package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

const N = 100000

func writeUnbuffered() time.Duration {
	f, err := os.Create("unbuffered.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	start := time.Now()

	for i := 0; i < N; i++ {
		line := fmt.Sprintf("line %d\n", i)
		_, err := f.Write([]byte(line))
		if err != nil {
			panic(err)
		}
	}

	return time.Since(start)
}

func writeBuffered() time.Duration {
	f, err := os.Create("buffered.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	writer := bufio.NewWriter(f)

	start := time.Now()

	for i := 0; i < N; i++ {
		line := fmt.Sprintf("line %d\n", i)
		_, err := writer.WriteString(line)
		if err != nil {
			panic(err)
		}
	}

	writer.Flush()

	return time.Since(start)
}

func main() {
	t1 := writeUnbuffered()
	t2 := writeBuffered()

	fmt.Println("Unbuffered time:", t1)
	fmt.Println("Buffered time:  ", t2)
}
