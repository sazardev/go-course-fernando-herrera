package main

import (
	"fmt"
)

func main() {
	type person struct {
		name string
		age  int
		pet  string
	}

	var people struct {
		name string
		age  int
		pet  string
	}

	pet := struct {
		name string
		kind string
	}{
		name: "duende",
		kind: "poodle",
	}

	people.name = "ricardo"
	people.age = 10
	people.pet = "hhusky"

	ricardo := person{
		name: "pedro",
		age:  10,
		pet:  "husly",
	}

	fmt.Println(ricardo)
	fmt.Println(people)
	fmt.Println(pet)
}
