package main

import (
	"fmt"
)

type Saiyan struct {
	Name   string
	Power  int
	Father *Saiyan
}

func main() {
	goku := &Saiyan{
		Name:   "Goku",
		Power:  9000,
		Father: nil,
	}
	gohan := new(Saiyan)
	gohan.Name = "Gohan"
	gohan.Power = 1001
	gohan.Father = &Saiyan{
		Name:   "Goku",
		Power:  9001,
		Father: nil,
	}

	//picolo := NewSaiyan("picolo", 7500)
	goku.Super()
	// fmt.Println(goku.Power)
	fmt.Printf("%s has power: %d and father is %s", gohan.Name, gohan.Power, gohan.Father.Name)
}

func NewSaiyan(name string, power int) Saiyan {
	return Saiyan{
		Name:  name,
		Power: power,
	}
}

func (s *Saiyan) Super() {
	s.Power += 10000
}
