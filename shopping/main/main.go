package main

import (
	"fmt"

	"golang-pratice.com/m/shopping"
)

func main() {
	shopping.CreateProductItem(434)
	fmt.Println(shopping.Priceheck(34))
}
