package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type idCount struct {
	id    int
	count int
}

// parseNumbers parses a string containing numbers separated by newlines into a slice of integers.
func parseNumbers(text string) ([]int, error) {
	parts := strings.Split(text, "\n")
	var numbers []int
	for i, line := range parts {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			continue
		}
		n, err := strconv.Atoi(trimmedLine)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		numbers = append(numbers, n)
	}
	return numbers, nil
}

// mapNumbersOccurrences takes a slice of integers and returns a map where the keys are the unique integers and the values are their respective counts in the slice.
func mapNumbersOccurrences(numbers []int) map[int]int {
	occurrences := make(map[int]int)
	for _, n := range numbers {
		occurrences[n]++
	}
	return occurrences
}

// topNOccurrences takes a map of integer occurrences and an integer n, and returns a slice of the top n occurrences sorted by count in descending order.
func topNOccurrences(occurrences map[int]int, n int) []idCount {
	pairs := make([]idCount, 0, len(occurrences))
	for id, count := range occurrences {
		pairs = append(pairs, idCount{id: id, count: count})
	}
	slices.SortFunc(pairs, func(a, b idCount) int {
		return cmp.Compare(b.count, a.count)
	})
	if n > len(pairs) {
		n = len(pairs)
	}
	return pairs[:n]
}

// main is the entry point of the program. It reads a file containing numbers, counts their occurrences, and prints the top N occurrences along with their product.
// Usage: go run ./day1 day1/input.txt
func main() {
	const topCount = 3
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: go run ./day1 <input-file>\n")
		os.Exit(1)
	}
	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read %q: %v\n", os.Args[1], err)
		os.Exit(1)
	}
	text := string(content)
	numbers, err := parseNumbers(text)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot parse numbers: %v\n", err)
		os.Exit(1)
	}
	amount := len(numbers)
	fmt.Printf("Amount of numbers: %d\n", amount)
	occurrences := mapNumbersOccurrences(numbers)
	topOccurrences := topNOccurrences(occurrences, topCount)
	if len(topOccurrences) != topCount {
		fmt.Fprintf(os.Stderr, "not enough unique numbers to find top %d occurrences\n", topCount)
		os.Exit(1)
	}
	fmt.Printf("Top %d occurrences: %v\n", topCount, topOccurrences)
	product := 1
	for _, pair := range topOccurrences {
		product *= pair.id
	}
	fmt.Printf("Product of top %d IDs: %d\n", topCount, product)
}
