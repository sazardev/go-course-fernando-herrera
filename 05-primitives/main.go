package main

import "fmt"

func main() {
	a := 10
	au := uint8(1)
	b := 10.0
	c := "hello"
	d := true
	e := 'a'
	f := 1 + 2i

	fmt.Printf("a=%d (%T)\n", a, a)
	fmt.Printf("au=%d (%T)\n", au, au)
	fmt.Printf("b=%.2f (%T)\n", b, b)
	fmt.Printf("c=%s (%T)\n", c, c)
	fmt.Printf("d=%v (%T)\n", d, d)
	fmt.Printf("e=%c (%T)\n", e, e)
	fmt.Printf("f=%v (%T)\n", f, f)
}
