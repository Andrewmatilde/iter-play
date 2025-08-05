package main

import (
	"fmt"
	"iter"
	"log"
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

func iterHandling(iSlice []int) iter.Seq[int] {
	iChan := make(chan int, len(iSlice))

	go func() {
		defer close(iChan)
		wg := sync.WaitGroup{}
		for i := range iSlice {
			wg.Add(1)
			log.Printf("iterHandling.go.1: %d\n", i)
			go func() {
				defer wg.Done()
				iChan <- iterRes(i)
			}()
		}
		wg.Wait()
	}()

	return func(yield func(int) bool) {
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
	iterSlice := iterHandling(iSlice)
	sum := Sum(iterSlice)
	if sum != 45 {
		log.Printf("sum: %d\n", sum)
	}
	d := time.Since(t)
	fmt.Printf("Iteration time: %s\n", d)
}
