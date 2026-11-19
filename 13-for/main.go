package main

import "fmt"

func main() {
	modernFor()
	forWithCustomSum()
	infiniteFor()
	iterateFromArray()
	iterateFromArrayNoIndex()
}

func iterateFromArray() {
	evenNumbers := []int{2, 4, 6, 8, 10, 12}

	for index, value := range evenNumbers {
		fmt.Println(index, value)
	}
}

func iterateFromArrayNoIndex() {
	evenNumbers := []int{2, 4, 6, 8, 10, 12}

	for _, value := range evenNumbers {
		fmt.Println(value)
	}
}

func infiniteFor() {
	n := 0
	for {
		n++
		fmt.Println("Number: ", n)

		if n == 10 {
			return
		}
	}
}

func modernFor() {
	for i := range 10 {
		fmt.Println(i)
	}
}

func forWithCustomSum() {
	for i := 0; i < 10; {
		fmt.Println(i)
		if i%2 == 0 {
			i++
		} else {
			i += 2
		}
	}
}
