package main

import (
	"fmt"
	"math/rand"
)

func main() {
	shouldBuy := true
	debts := true

	if shouldBuy {
		if debts {
			fmt.Println("Tenemos deudas que pagar :(")
		} else {
			fmt.Println("No tenemos deudas :)")
		}
	} else {
		fmt.Println("No podemos comprar")
	}

	if n := rand.Intn(10); n == 0 {
		fmt.Printf("Numero: %d", n)
		fmt.Println("Numero cero")
	} else if n > 5 {
		fmt.Printf("Numero: %d", n)
		fmt.Println("n es mayor a 5")
	} else {
		fmt.Printf("Numero: %d", n)
		fmt.Println("n es menor a 5")
	}

	x := 10

	if x > 5 {
		fmt.Println(x)
		// a simple example from a shadow variables
		x := 5
		fmt.Println(x)
	}

	fmt.Println(x)
}
