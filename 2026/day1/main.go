package main

import (
	"fmt"
	"os"
)

// Reads the puzzle input given as the first argument and prints it.
// Usage: go run ./day1 day1/input.txt
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./day1 <input-file>")
		os.Exit(1)
	}
	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read %q: %v\n", os.Args[1], err)
		os.Exit(1)
	}
	fmt.Print(string(content))
}
