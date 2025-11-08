package main

import (
	"fmt"
	"sync"
)

func generateNumbers(total int, ch chan<- int) {
	//defer wg.Done()
	for i := 1; i <= total; i++ {
		fmt.Println("Generating numbers", i)
		ch <- i
	}
}

func printNumbers(idx int, ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := range ch {
		fmt.Printf("%d: read %d from channel\n", idx, i)
	}
}

func main() {
	var wg sync.WaitGroup
	numbersChan := make(chan int)
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go printNumbers(i, numbersChan, &wg)
	}
	generateNumbers(5, numbersChan)

	close(numbersChan)
	fmt.Println("Waiting for goroutiens to finish...")
	wg.Wait()
	fmt.Println("Done!")
}
