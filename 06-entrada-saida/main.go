package main

import (
	"fmt"
)

func main() {
	var name string
	var age int

	fmt.Println("Ingresa tu nombre:")
	fmt.Scan(&name)

	fmt.Println("Ingresa tu edad:")
	fmt.Scan(&age)

	fmt.Printf("Hola %s, tienes %d anios", name, age)
}
