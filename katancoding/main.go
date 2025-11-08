package main

import (
	"fmt"
	// "github.com/katancoding/vm"
)

type VendingMachine interface {
	GetDrink(money int64, brand string) string
}

type Application struct {
	vm VendingMachine
}

func (this Application) Run() {
	myDrink := this.vm.GetDrink(15, "Cola")
	fmt.Println(myDrink)
}

func newApplication(vm VendingMachine) *Application {
	return &Application{vm}
}

func main() {

	// vendingMachine := vm.New()
	// app := newApplication(vendingMachine)

	//s := "hello"
	//c := []byte(s) // convert string to []byte type
	//c[0] = 'c'
	//c[2] = 'h'
	//s2 := string(c) // convert back to string type
	//fmt.Printf("%s\n", s2)
	//app.Run()
	var array = [10]byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j'}
	// var aSlice,bSlice []byte

	aSlice := array[3:7]
	//fmt.Printf("%s\n", aSlice)
	fmt.Println(cap(aSlice))
	//bSlice = aSlice[0:7]
	//fmt.Printf("%s\n", bSlice)
	//ss := string(bSlice[1:])
	//fmt.Println(ss)
	//fmt.Printf(": %s\n ", ss)

	newSlice := array[7:10]
	fmt.Println(string(newSlice))
	fmt.Println(cap(newSlice))
}
