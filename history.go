package main

import (
	"fmt"
)

var calculationHistory []string
const maxHistorySize = 50

func AddToHistory(calculation string) {
	calculationHistory = append([]string{calculation}, calculationHistory...)
	if len(calculationHistory) > maxHistorySize {
		calculationHistory = calculationHistory[:maxHistorySize]
	}
}

func ShowHistory() {
	fmt.Println("\n")
	fmt.Println("          CALCULATION HISTORY")
	fmt.Println("")

	if len(calculationHistory) == 0 {
		fmt.Println("No calculations in history.")
		return
	}

	for i, calculation := range calculationHistory {
		fmt.Printf("%d. %s\n", i+1, calculation)
	}
}
