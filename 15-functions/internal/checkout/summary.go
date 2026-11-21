package checkout

import (
	"fmt"
	"time"
)

func PrintHeader(title string) {
	fmt.Printf("\n== %s ==\n", title)
}

func PrintDivier() {
	fmt.Println("====================================")
}

func PrintKV(key string, value string) {
	fmt.Printf("%-12s: %v\n", key, value)
}

func PrintKVExtra(key string, value string, extra string) {
	fmt.Printf("%-12s: %v %v\n", key, value, extra)
}

func Track(name string) func() {
	start := time.Now()

	return func() {
		PrintKV("Time:"+name, time.Since(start).String())
	}
}
