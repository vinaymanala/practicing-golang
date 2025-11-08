package main

// import "fmt"

type Saiyan struct {
	Name    string
	Friends map[string]*Saiyan
}

/*
func main() {
	lookup := make(map[string]int)
	lookup["goku"] = 9001
	// power, exists := lookup["vegeta"]
	goku := &Saiyan{
		Name:    "Goku",
		Friends: make(map[string]*Saiyan),
	}
	krillian := &Saiyan{
		Name:    "Krillian",
		Friends: nil,
	}

	goku.Friends["krillian"] = krillian

	for key, value := range goku.Friends {
		fmt.Print(key, value.Name)
	}
}
*/
