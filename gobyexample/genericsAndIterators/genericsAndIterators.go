package main

import (
	"fmt"
	"iter"
	"slices"
)

func SlicesIndex[S ~[]E, E comparable](s S, v E) int {
	for i := range s {
		if s[i] == v {
			return i
		}
	}
	return -1
}

type List[T any] struct {
	head, tail *element[T]
}

type element[T any] struct {
	next *element[T]
	val  T
}

func (lst *List[T]) Push(v T) {
	if lst.tail == nil {
		lst.head = &element[T]{val: v}
		lst.tail = lst.head
	} else {
		lst.tail.next = &element[T]{val: v}
		lst.tail = lst.tail.next
	}
}

func (lst *List[T]) PrintAll() []T {
	var elements []T
	for e := lst.head; e != nil; e = e.next {
		elements = append(elements, e.val)
	}
	return elements
}

func (lst *List[T]) All() iter.Seq[T] {
	return func(yeild func(T) bool) {
		for e := lst.head; e != nil; e = e.next {
			if !yeild(e.val) {
				return
			}
		}
	}
}

func genFib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 1, 1

		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

func main() {

	// SlicesIndex Generics
	myslice := []int{10, 20, 30, 40}

	fmt.Println(SlicesIndex(myslice, 30))

	// LinkedList Generics
	list := List[int]{}
	list.Push(10)
	list.Push(20)
	list.Push(30)

	fmt.Println(list.PrintAll())

	for e := range list.All() {
		fmt.Println(e)
	}

	alls := slices.Collect(list.All())
	fmt.Println("From slices.collect:", alls)

	count := 0
	for n := range genFib() {
		count++
		if n >= 10 {
			break
		}
		fmt.Printf("Fib %v = %v\n", count, n)
	}
}
