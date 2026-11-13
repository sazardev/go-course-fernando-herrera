package main

import (
	"fmt"
	"slices"
)

func main() {
	x := []int{1, 2, 3, 4, 5}
	y := []int{1, 2, 3, 4, 4}
	z := []int{1, 2, 3, 4, 5}

	fmt.Println(x)
	fmt.Println(y)
	fmt.Println(z)

	fmt.Println("Is x equal to y?")
	fmt.Println(slices.Equal(x, y))
	fmt.Println("Is x equal to z?")
	fmt.Println(slices.Equal(x, z))
	fmt.Println("Is y equal to z?")
	fmt.Println(slices.Equal(y, z))
	fmt.Println(x[0:3])
	fmt.Println(x[1:3])
	fmt.Println(x[:])
}
