package checkout

import "fmt"

func PrintHeader(title string) {
	fmt.Printf("\n== %s ==\n", title)
}

func PrintDivier() {
	fmt.Println("====================================")
}

func PrintKV(key string, value string) {
	fmt.Printf("%-12s: %v\n", key, value)
}
