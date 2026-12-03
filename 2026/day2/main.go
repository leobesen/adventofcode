package main

import (
	"fmt"
	"os"
	"strings"
)

// mapColorsOccurrences counts the occurrences of each character in the given slice of runes and returns a map with the character as the key and its count as the value.
func mapColorsOccurrences(runes []rune) map[rune]int {
	occurrences := make(map[rune]int)
	for _, n := range runes {
		occurrences[n]++
	}
	return occurrences
}

// reverseString takes a string as input and returns a new string with the characters in reverse order.
func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// totalStepsToExecuteProgram calculates the total number of steps required to execute the given program based on the provided colors. It iterates through each letter in the program and counts the steps needed to match the current letter with the corresponding color in a cyclic manner.
func totalStepsToExecuteProgram(program, colors string) int {
	totalSteps := 0
	for _, letter := range program {
		totalSteps++
		for rune(colors[totalSteps%len(colors)]) != letter {
			totalSteps++
		}
	}
	return totalSteps
}

// main reads the puzzle input given as the first argument and solves day 2.
// Usage: go run ./day2 day2/program.txt
func main() {
	const colors = "roygbv"
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: go run ./day2 <program-file>\n")
		os.Exit(1)
	}
	program, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read %q: %v\n", os.Args[1], err)
		os.Exit(1)
	}
	programText := strings.TrimSpace(string(program))
	// Print first 10 characters of the program for verification
	if len(programText) > 10 {
		fmt.Printf("First 10 characters of program: %q\n", programText[:10])
	} else {
		fmt.Printf("Program: %q\n", programText)
	}
	totalSteps := totalStepsToExecuteProgram(programText, colors)
	fmt.Printf("Part 1 - Final total steps after executing program: %d\n", totalSteps)

	occurrences := mapColorsOccurrences([]rune(programText))
	newProgram := make([]rune, 0, len(programText))
	for i := 0; i < occurrences['r']; i++ {
		newProgram = append(newProgram, 'r')
	}
	colorsWithoutR := strings.ReplaceAll(colors, "r", "")
	colorsReverse := reverseString(colorsWithoutR)
	for _, letter := range colorsReverse {
		for i := 0; i < occurrences[letter]; i++ {
			newProgram = append(newProgram, letter)
		}
	}
	totalSteps = totalStepsToExecuteProgram(string(newProgram), colors)
	fmt.Printf("Part 2 - Final total steps after executing program: %d\n", totalSteps)
}
