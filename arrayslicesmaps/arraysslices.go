package main

import (
	"fmt"
	"math/rand"
	"sort"
)

func check_capacity(capacity int64) {
	scores := make([]int, 0, capacity)
	c := cap(scores)
	fmt.Println("Initial capacity", c)

	for i := 0; i < 25; i++ {
		scores = append(scores, i)

		if cap(scores) != c {
			c = cap(scores)
			fmt.Println("Changed capacity", c)
		}
		fmt.Println(scores)
	}

}

func getSlice() {
	scores := []int{1, 2, 3, 4, 5}
	slice := scores[2:4]
	slice[0] = 99
	fmt.Println(scores)
}

func removeAtIndex(source []int, index int) []int {
	lastIndex := len(source) - 1
	source[index], source[lastIndex] = source[lastIndex], source[index]
	return source[:lastIndex]
}

func remove(s []int) {
	new_s := removeAtIndex(s, 2)
	fmt.Println(new_s)
}

func useCopyAndRand() {
	scores := make([]int, 100)
	for i := 0; i < 100; i++ {
		scores[i] = int(rand.Int31n(1000))
	}
	sort.Ints(scores)

	worst := make([]int, 0)
	// copy(worst[1:4], scores[:2])
	for i := range 3 {
		worst = append(worst, scores[i])
	}
	fmt.Println(worst, scores[:5])
}

func main() {
	// scores := []int{1, 2, 3, 4, 5}
	//useCopyAndRand()
	//remove(scores)
	check_capacity(3)
	// getSlice()
}
