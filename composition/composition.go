package main

import "fmt"

type Person struct {
	Name string
}

type Saiyan struct {
	*Person
	Power int
}

func (p *Person) Introduce() {
	fmt.Printf("name: %s", p.Name)
}

func (s *Saiyan) Print() {
	fmt.Printf("Name: %s and Power is: %d", s.Name, s.Power)
}

func main() {
	fmt.Println("Hello world")
	goku := &Saiyan{Person: &Person{Name: "Goku"}, Power: 9001}
	// fmt.Printf("It's over %d \n", power)
	goku.Print()
}
