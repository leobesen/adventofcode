package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: go run ./day3 <input-file>\n")
		os.Exit(1)
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()
	var grid []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
		os.Exit(1)
	}
	if len(grid) == 0 {
		fmt.Fprintf(os.Stderr, "input file is empty\n")
		os.Exit(1)
	}
	rowLength := len(grid[0])
	rowCount := len(grid)
	fmt.Printf("Grid dimensions: %d rows, %d columns\n", rowCount, rowLength)
	numberOfTrees := 0
	numberOfSquares := 0
	for r := range rowCount {
		for c := range rowLength {
			if grid[r][c] != '#' {
				continue
			}
			numberOfTrees++
			for d := 1; r+d < rowCount && c+d < rowLength; d++ {
				if grid[r+d][c] == '#' && grid[r][c+d] == '#' && grid[r+d][c+d] == '#' {
					numberOfSquares++
				}
			}
		}
	}
	fmt.Printf("Number of trees: %d\n", numberOfTrees)
	fmt.Printf("Part 1 - Number of squares of trees: %d\n", numberOfSquares)

	// Part 2.
	numberOfTrees = 0
	numberOfSquaresRotate := 0
	for ar := range rowCount - 1 {
		for ac := range rowLength {
			if grid[ar][ac] != '#' {
				continue
			}
			// Here we have point A at (ar, ac).
			for br := ar + 1; br < rowCount; br++ {
				for bc := ac + 1; bc < rowLength; bc++ {
					if grid[br][bc] != '#' {
						continue
					}
					// Here we have point B at (br, bc).
					dr := br - ar
					dc := bc - ac
					Cr := br + dc
					Cc := bc - dr
					if Cr >= rowCount || Cc < 0 {
						continue
					}
					if grid[Cr][Cc] != '#' {
						continue
					}
					Dr := ar + dc
					Dc := ac - dr
					if Dc < 0 {
						continue
					}
					if grid[Dr][Dc] == '#' {
						numberOfSquaresRotate++
					}
				}
			}
		}
	}
	fmt.Printf("Part 2 - Number of squares of trees rotated: %d\n", numberOfSquaresRotate)
	totalSquares := numberOfSquares + numberOfSquaresRotate
	fmt.Printf("Total number of squares of trees: %d\n", totalSquares)
}
