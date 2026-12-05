package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: go run ./day4 <input-file>\n")
		os.Exit(1)
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()
	total := 0
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
		total += minInstructions(line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Part 1:", total)
	fmt.Println("Part 2:", minInstructions(strings.Join(lines, "")))
}

// minInstructions returns the smallest k whose repeating k-instruction
// pattern can print barcode. Example: minInstructions("?rv") == 2.
func minInstructions(barcode string) int {
	for k := 1; k <= len(barcode); k++ {
		if fitsPeriod(barcode, k) {
			return k
		}
	}
	return 0 // only reached for an empty line
}

// fitsPeriod reports whether every known letter in the same slot (i % k)
// is equal; '?' matches anything. Example: fitsPeriod("?rv", 2) == true.
func fitsPeriod(barcode string, k int) bool {
	slots := make([]byte, k)
	for i := 0; i < len(barcode); i++ {
		slot := i % k
		letter := barcode[i]
		if letter == '?' {
			continue
		}
		if slots[slot] == 0 {
			slots[slot] = letter
			continue
		}
		if slots[slot] != letter {
			return false
		}
	}
	return true
}
