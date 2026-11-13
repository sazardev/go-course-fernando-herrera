package main

import (
	"fmt"
	"slices"
)

func main() {
	myString := "Hola mundo"
	fmt.Println(myString)

	myByte := myString[0]
	fmt.Println(myByte)

	sliceTwo := myString[1:3]
	sliceThree := myString[:7]
	stringReversed := Reverse(myString)

	fmt.Println(sliceTwo)
	fmt.Println(sliceThree)
	fmt.Println(stringReversed)
}

func Reverse(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}
