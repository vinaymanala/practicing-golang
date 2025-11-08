package shopping

import (
	"fmt"

	"golang-pratice.com/m/shopping/db"
)

func CreateProductItem(id int) {
	item, err := db.CreateItem(id, 9.001)
	if err != nil {
		fmt.Println("Failed", err)
		return
	}
	fmt.Println("Success", item.Id, "created")
}

func Priceheck(itemId int) (float64, bool) {
	item := db.LoadItem(itemId)
	if item == nil {
		return 0, false
	}
	return item.Price, true
}
