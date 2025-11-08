package main

import (
	"errors"
	"fmt"
)

func f(n int) (int, error) {
	if n == 42 {
		return -1, errors.New("Can't work with age 42")
	}
	return n + 3, nil
}

var ErrorOutOfTea = errors.New("no more tea available")
var ErrPower = errors.New("can't boil water")

func makeTea(arg int) error {
	if arg == 2 {
		return ErrorOutOfTea
	} else if arg == 4 {
		return fmt.Errorf("making tea: %w", ErrPower)
	}
	return nil
}

// Custom errors
type argError struct {
	arg     int
	message string
}

func (e *argError) Error() string {
	return fmt.Sprintf("%d - %s", e.arg, e.message)
}

func ff(arg int) (int, error) {
	if arg == 43 {
		return -1, &argError{arg, "Can't work with 43"}
	}
	return arg + 3, nil
}

func main() {
	for _, i := range []int{3, 42} {
		if r, e := f(i); e != nil {
			fmt.Println("f failed", e)
		} else {
			fmt.Println("f worked", r)
		}
	}

	for i := range 5 {
		if err := makeTea(i); err != nil {
			if errors.Is(err, ErrorOutOfTea) {
				fmt.Println("We should buy more tea!")
			} else if errors.Is(err, ErrPower) {
				fmt.Println("Now, its dark.")
			} else {
				fmt.Printf("unknown error %s\n", err)
			}
			continue
		}
		fmt.Println("Tea is ready")
	}

	// Custom errors
	_, err := ff(43)
	var ae *argError
	if errors.As(err, &ae) {
		fmt.Println(ae.arg)
		fmt.Println(ae.message)
	} else {
		fmt.Println("err doesn't match together")
	}
}
