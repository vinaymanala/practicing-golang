package main

import "fmt"

/*
🧭 Mental Model (How to Think About It)

Senders are responsible for closing the channel.
Receivers should never close a channel they didn’t create.

Once closed:

Receivers can continue consuming until buffer is empty.

After that, they get zero values with ok=false.

Forgetting to close leads to deadlocks.

Closing too early or sending after close leads to panics.
*/

// closing channels

func main() {

	jobs := make(chan int, 5)
	done := make(chan bool)

	go func() {
		for {
			j, more := <-jobs
			if more {
				fmt.Println("receiving more jobs...", j)
			} else {
				fmt.Println("received all jobs", j)
				done <- true
				return
			}
		}
	}()

	for j := 1; j <= 3; j++ {
		jobs <- j
		fmt.Println("send job", j)
	}
	close(jobs)
	fmt.Println("send all jobs")

	<-done

	_, ok := <-jobs
	fmt.Println("received more jobs", ok)

}
