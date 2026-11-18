package main

import (
	"fmt"
)

func main() {
	nilMap := map[string]int{}

	fmt.Println(nilMap)

	totalWins := map[string]int{}
	totalWins["Los domadores"] = 1
	totalWins["Los sedentarios"] = 2
	totalWins["Los fernandos"] = 3

	fmt.Printf("Total wins: %v", totalWins)

	// Map literal
	teams := map[string][]string{
		"Los domadores": {
			"Omar",
			"Juan",
			"Pedro",
		},
		"Los sedentarios": {
			"Juan",
			"Pedro",
			"Xavi",
		},
		"Los fernandos": {
			"Juan",
			"Pedro",
			"Xavi",
		},
	}

	secondTeams := map[string][]string{
		"Equipo 1": {
			"Juan",
			"Pedro",
			"Xavi",
		},
		"Equipo 2": {
			"Juan", "Pedro",
			"Xavi",
		},
		"Equipo 3": {
			"Juan",
			"Pedro",
			"Xavi",
		},
	}

	fmt.Println(teams)
	fmt.Println(secondTeams)

	fmt.Println(teams)
	delete(teams, "Los sedentarios")
	fmt.Println(teams)
	clear(teams)
	fmt.Println(teams)
}
