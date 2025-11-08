package main

import (
	"fmt"
)

func appendAnotherSlice() {
	a := []int{1, 3, 4}
	b := []int{9, 10, 11}
	a = append(a, b...)
	fmt.Println(a)
}

func learnMemory() (p, q *int) {
	p = new(int)
	// var p int
	fmt.Println(p)
	s := make([]int, 20)
	s[3] = 7
	r := -2
	println(s[3], r)
	return &s[3], &r
}

func checkMapKeyHasValue() {
	h := map[string]int{"two": 2, "three": 3}
	h["one"] = 1
	if val, ok := h["one"]; ok == true {
		fmt.Println(val)
	}
}

func checkTypeOfAnyWithSwitch() {
	var data any
	data = 12
	switch c := data.(type) {
	case string:
		fmt.Println(c, "its a string")
	case int:
		fmt.Println(c, "its a int")
	}

}

func sentenceFactory(myString string) func(before, after string) string {
	return func(before, after string) string {
		return fmt.Sprintf("%s %s %s", before, myString, after)
	}
}

func functionFactory() {
	d := sentenceFactory("summer")
	fmt.Println(d("A beautiful", "day"))
}

func main() {
	//p, q := learnMemory()
	//fmt.Println(*p, *q)
	// var a any = 32
	// result := a.(int) + 10
	// fmt.Printf("%T and result: %d", a, result)
	// checkMapKeyHasValue()
	functionFactory()
}
