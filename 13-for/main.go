package main

import "fmt"

func main() {
	modernFor()
	forWithCustomSum()
	infiniteFor()
	iterateFromArray()
	iterateFromArrayNoIndex()
	iterateMaps()
	tagsFor()
	continueFrom()
}

func continueFrom() {
	examples := []string{
		"hola", "carambola", "bola", "polola", "papita",
	}

outer:
	for _, example := range examples {
		fmt.Println(example)

		for i, v := range example {
			if v == 'a' {
				continue outer
			}
			fmt.Println(i, v, string(v))
		}
	}
}

func tagsFor() {
	examples := []string{
		"hola", "carambola", "bola", "polola", "papita",
	}

	for _, example := range examples {
		fmt.Println(example)

		for i, v := range example {
			fmt.Println(i, v, string(v))
		}

	}
}

func iterateMaps() {
	myMap := map[string]string{"key1": "value1", "key2": "value2"}

	for key, value := range myMap {
		fmt.Println(key, value)
	}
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
