package main

import (
	"fmt"
	"iter"
	"log"
	"slices"
	"sync"
	"time"
)

func iterRes(i int) int {
	log.Printf("iterRes: %d\n", i)
	if (i+1)%3 == 0 {
		time.Sleep(time.Second)
		return i
	}
	return i
}

func iterHandling(chunks iter.Seq[[]int]) iter.Seq[int] {
	return func(yield func(int) bool) {
		iChan := make(chan int, 100)
		go func() {
			defer close(iChan)
			wg := sync.WaitGroup{}

			for chunk := range chunks {
				log.Printf("chunk: %d\n", chunk)
				wg.Add(1)
				go func(chunkData []int) {
					defer wg.Done()
					chunkSum := 0
					for _, i := range chunkData {
						log.Printf("iterHandling.go.1: %d\n", i)
						result := iterRes(i)
						chunkSum += result
					}
					log.Printf("chunk %v sum = %d\n", chunkData, chunkSum)
					iChan <- chunkSum
				}(chunk)
			}
			wg.Wait()
		}()

		for v := range iChan {
			if !yield(v) {
				return
			}
		}
	}
}

func Sum(seq iter.Seq[int]) int {
	sum := 0
	for i := range seq {
		log.Printf("Sum: %d\n", i)
		sum += i
	}
	return sum
}

func main() {
	iSlice := make([]int, 10)
	for i := range iSlice {
		iSlice[i] = i
	}

	t := time.Now()

	// Process all chunks through iterHandling
	iterSlice := iterHandling(Chunk(2, slices.Values(iSlice)))
	totalSum := Sum(iterSlice)

	if totalSum != 45 {
		log.Printf("total sum: %d\n", totalSum)
	}
	d := time.Since(t)
	fmt.Printf("Iteration time: %s\n", d)
}

func Chunk[T any](batchSize int, src iter.Seq[T]) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		next, stop := iter.Pull(src)
		defer stop()

		for {
			batch := make([]T, 0, batchSize)
			for i := 0; i < batchSize; i++ {
				v, ok := next()
				if !ok {
					break
				}
				batch = append(batch, v)
			}
			if len(batch) == 0 {
				return
			}
			if !yield(batch) {
				return
			}
		}
	}
}
