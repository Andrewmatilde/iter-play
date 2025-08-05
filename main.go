package main

import (
	"fmt"
	"slices"
	"time"
)

func iterRes(i int) int {
	if (i+47)%1000 == 0 {
		time.Sleep(time.Second)
		return i
	}
	return i
}

func iterHandling(iSlice []int) []int {
	return slices.Collect(func(yeild func(int) bool) {
		for i := range iSlice {
			if !yeild(iterRes(i)) {
				return
			}
		}
	})
}

func main() {
	iSlice := make([]int, 10*100)

	t := time.Now()
	iterHandling(iSlice)
	d := time.Since(t)
	fmt.Printf("Iteration time: %s\n", d)
}
