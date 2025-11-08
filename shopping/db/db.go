package db

import "fmt"

type Item struct {
	Id    int
	Price float64
}

func CreateItem(id int, price float64) (*Item, error) {
	if id < 0 {
		return nil, fmt.Errorf("Id is required")
	}
	if price < 0 {
		return nil, fmt.Errorf("Price is required")
	}
	return &Item{
		Id:    id,
		Price: price,
	}, nil
}

func LoadItem(id int) *Item {

	return &Item{
		Price: 9.001,
	}
}
