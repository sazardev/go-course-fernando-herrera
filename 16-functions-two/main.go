package main

import "fmt"

func main() {
	ok := PrintOK("Todo en orden")

	fmt.Println(ok)

	demoDeferLifo()
}

func PrintOK(msg string) string {
	fmt.Printf("Ok - %s\n", msg)

	return msg
}

func demoDeferLifo() {
	defer fmt.Println("1")
	defer fmt.Println("2")
	defer fmt.Println("3")
	defer fmt.Println("4")
	defer fmt.Println("5")
}
