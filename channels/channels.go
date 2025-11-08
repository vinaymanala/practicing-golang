package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Worker struct {
	id int
}

func (w Worker) process(c chan int) {
	for {
		data := <-c
		fmt.Printf("Worker %d got data %d", w.id, data)
	}
}

func main() {
	fmt.Println("Hello world from channels")
	c := make(chan int)
	for i := 0; i < 5; i++ {
		worker := Worker{id: i}
		go worker.process(c)
	}

	for {
		c <- rand.Int()
		time.Sleep(time.Millisecond * 50)
	}
}
