package main

import (
	"fmt"
	"maps"
	"slices"
	"time"
	"unicode/utf8"
)

func checkForLoops() {
	i := 3
	var h int = 3
	for h > 0 {
		fmt.Println(i)
		h--
	}

	for j := 0; j < i; j++ {
		fmt.Println(j)
	}

	for k := range i {
		fmt.Println(k)
	}

	for {
		fmt.Println("for with break statement")
		break
	}

}

func checkIfAndSwitchStatements() {
	check := 3

	if check < 2 {
		fmt.Println("Check is less than 2")
	} else {
		fmt.Println("Check is more than 2")
	}

	if tocheck := check; tocheck == 3 {
		fmt.Println("Check is eq to 3")
	}

	t := time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("Its before noon")
	case check < 2:
		fmt.Println("Check is less than 2")
	default:
		fmt.Println("Its after noon")
	}

	whatAmI := func(i any) {
		switch t := i.(type) {
		case int:
			fmt.Println("Its an int", t)
		case bool:
			fmt.Println("Its a bool", t)
		}
	}
	whatAmI(check)
}

func checkArrays() {
	b := []int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b)

	c := [...]int{100, 3: 400, 500}
	fmt.Println("idx:", c)
}

func checkSlices() {
	var s []string
	fmt.Println("uninit:", s, s == nil, len(s) == 0)
	t := []string{"g", "h", "i"}
	fmt.Println("dcl:", t)
	t2 := []string{"g", "h", "i"}

	if slices.Equal(t, t2) {
		fmt.Println("t and t2 slices are equal")
	}

	twoD := make([][]int, 3)
	for i := range 3 {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)
		for j := range innerLen {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d", twoD)
}

func checkMaps() {
	m := make(map[string]int)
	fmt.Println("m before init:", m)
	m["k1"] = 32
	m["k2"] = 54

	// n := make(map[string]int)
	n := maps.Clone(m)
	n["k3"] = 66
	if maps.Equal(m, n) {
		fmt.Println("m and n are Equal")
	}
	fmt.Println(m, n)

	fmt.Println("m:", m)
}

func checkVariadicFunc() {
	nn := []int{1, 2, 3, 4, 5}
	func(nums ...int) {
		fmt.Print(nums, " ")
		total := 0

		for _, n := range nums {
			total += n
		}
		fmt.Print("sum: ", total)
	}(nn...)
}

func checkRecursive() {
	var fib func(n int) int

	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}
	fmt.Println("Fib of 7:", fib(7))

	var fact func(n int) int

	fact = func(n int) int {
		if n <= 2 {
			return n
		}
		return n * fact(n-1)
	}

	fmt.Println("Fact of 7:", fact(7))
}

func checkPointerValues() {
	i := 1
	zeroVal := func(iVal int) {
		iVal = 0
	}

	zeroPtr := func(iptrVal *int) {
		*iptrVal = 0
	}

	fmt.Println("initial:", i)

	zeroVal(i)

	fmt.Println("after:", i)

	fmt.Println("initial", i)
	zeroPtr(&i)

	fmt.Println("after ptr", i)
}

func checkStringAndRunes() {
	const s = "hello"
	runeValue, width := utf8.DecodeRuneInString(s[2:])
	fmt.Printf("%#U, %d", runeValue, width)
}

func checkStructs() {

	type Person struct {
		name string
		age  int
	}

	newPerson := func(name string) *Person {
		p := Person{name: name, age: 26}
		return &p
	}

	np := newPerson("Veetesh")
	fmt.Println(Person{name: "Black", age: 54})
	fmt.Println(&Person{name: "White", age: 43})
	fmt.Println(np.name, np.age)
}

func checkEnums() {

	type ServerState int

	const (
		StateIdle ServerState = iota
		StateConnected
		StateError
		StateRetrying
	)

	/* var stateName = map[ServerState]string{
		StateIdle:      "idle",
		StateConnected: "connected",
		StateError:     "error",
		StateRetrying:  "retrying",
	}*/

	/* func (ss ServerState) String() string {
		return stateName[ss]
	} */

	/* func transition(s ServerState) ServerState {
		switch s {
		case StateIdle:
			return StateConnected
		case StateConnected, StateRetrying:
			return StateIdle
		case StateError:
			return StateError
		default:
			panic(fmt.Errorf("unknown state: %s", s))
		}
	}*/
}

func checkStructEmbeddings() {

	type base struct {
		num int
	}

	/*func (b base) describe() string {
		return fmt.Sprintf("base with num=%v", b.num)
	}*/

	type container struct {
		base
		str string
	}
	co := container{
		base: base{
			num: 1,
		},
		str: "from container name",
	}

	fmt.Printf("co={num: %v, str: %v}\n", co.num, co.str)
	fmt.Println("also with base we can call num", co.base.num)

	//fmt.Println("describe:", co.describe())

	type describer interface {
		describe() string
	}

	// var d describer = co

	// fmt.Println("describer:", d.describe())

}
func main() {
	//checkForLoops()
	// checkIfAndSwitchStatements()
	// checkArrays()
	// checkSlices()
	// checkMaps()
	// checkVariadicFunc()
	// checkRecursive()
	// checkPointerValues()
	// checkStringAndRunes()
	// checkStructs()
	// checkEnums()
	// checkStructEmbeddings()
}
