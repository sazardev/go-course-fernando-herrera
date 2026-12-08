package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func birthday(user *User) {
	user.Age++
}

func main() {
	user := User{"John", 30}
	birthday(&user)

	fmt.Println("User: ", user)

	a, b := 3, 5
	swap(&a, &b)

	fmt.Println("a: ", a)
	fmt.Println("b: ", b)
}

func swap(x, y *int) {
	*x, *y = *y, *x
}
