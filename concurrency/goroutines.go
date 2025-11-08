package main

import (
	"fmt"
	// "sync"
	"time"
)

// var (
//counter = 0
// lock    sync.Mutex
//)

func main() {
	c := make(chan string)

	go count("counting...", c)
	for msg := range c {
		fmt.Println(msg)
	}
	// ount("counting again...")
	// fmt.Scanln()
}

func count(value string, c chan string) {
	for i := 0; i < 5; i++ {
		c <- value
		fmt.Println(value)
		time.Sleep(time.Millisecond * 500)
	}
	close(c)
}

// func incr() {
//	lock.Lock()
//	defer lock.Unlock()
//	counter++
//	fmt.Println(counter)
// }
