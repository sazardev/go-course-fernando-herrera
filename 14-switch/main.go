package main

import "fmt"

func main() {
	for i := range 10 {
		switch i {
		case 0, 2, 4, 6, 8:
			fmt.Println(i, " es par")
		case 3, 5, 7, 9:
			fmt.Println(i, " es impar")
		default:
			fmt.Println(i, " es un numero")
		}
	}

	blankSwitch()
}

func blankSwitch() {
	a := 3

	switch {
	case a == 1:
		fmt.Println("a es 1")
	case a == 2:
		fmt.Println("a es 2")
	case a == 3:
		fmt.Println("a es 3")
	default:
		fmt.Println("a es un numero")
	}
}
