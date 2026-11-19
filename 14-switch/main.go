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
	b := 4

	switch {
	case a == 1:
		fmt.Println("a es 1")
	case a == 2:
		fmt.Println("a es 2")
	case a == 3:
		fmt.Println("a es 3")
	case b == 1:
		fmt.Println("b es 1")
	case b == 2:
		fmt.Println("b es 2")
	case b == 3:
		fmt.Println("b es 3")
	default:
		fmt.Println("a es un numero")
	}
}
