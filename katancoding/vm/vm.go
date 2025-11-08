package vm

import "fmt"

type VendingMachine struct{}

func New() *VendingMachine {
	return &VendingMachine{}
}

func (this VendingMachine) GetDrink(money int64, brand string) string {
	return fmt.Sprintf("ice cold %s\n", brand)
}
