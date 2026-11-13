package main

import "fmt"

const (
	AppName  = "Go Course"
	MaxUsers = 100
)

func main() {
	// Curso para ver las contantes
	name := "Omar"

	fmt.Println("Welcome to", AppName)
	fmt.Println("Max Users:", MaxUsers)
	fmt.Printf("Name: %s", name)
}
