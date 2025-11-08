package main

import (
	"context"
	"fmt"
	"time"
)

func doSomething(ctx context.Context) {
	//deadline := time.Now().Add(1500 * time.Millisecond)
	//ctx, cancelCtx := context.WithDeadline(ctx, deadline)
	ctx, cancelCtx := context.WithTimeout(ctx, 4000*time.Millisecond)
	defer cancelCtx()
	printCh := make(chan int)

	go doAnother(ctx, printCh)

	for i := 1; i <= 3; i++ {
		select {
		case printCh <- i:
			time.Sleep(1 * time.Second)
		case <-ctx.Done():
			break
		}
	}

	cancelCtx()

	time.Sleep(100 * time.Millisecond)

	fmt.Println("doSomething: finished")

}
func doAnother(ctx context.Context, printCh <-chan int) {
	for {
		select {
		case <-ctx.Done():
			if err := ctx.Err(); err != nil {
				fmt.Println("doAnother err:", err)
			}
			fmt.Println("doAnother: finished")
			return
		case num := <-printCh:
			fmt.Println("doAnother:", num)
		}
	}
}
func main() {
	ctx := context.Background()
	//ctx = context.WithValue(ctx, "mykey", "myvalue")

	doSomething(ctx)
}
