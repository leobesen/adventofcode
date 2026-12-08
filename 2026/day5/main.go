package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Operation is the kind of microwave button.
type Operation int

const (
	opAppend  Operation = iota // [A]
	opMul                      // [*A]
	opDiv                      // [/A]
	opReplace                  // [A->B]
	opOct                      // [oct]
	opBksp                     // [bksp]
)

// Button is one parsed microwave button. Example: [0->4] is
// Button{operation: opReplace, number: 0, replacer: 4}.
type Button struct {
	operation Operation
	number    int // A in [A], [*A], [/A], [A->B]
	replacer  int // B in [A->B]; 0 otherwise
}

// parseButton turns one bracketed label into a Button. Specific forms are
// checked first; append is the catch-all default, because "0->4" also
// starts with a digit. Example: parseButton("[*9]") == Button{opMul, 9, 0}.
func parseButton(label string) (Button, error) {
	inner := strings.Trim(label, "[]")
	switch {
	case inner == "oct":
		return Button{operation: opOct}, nil
	case inner == "bksp":
		return Button{operation: opBksp}, nil
	case strings.HasPrefix(inner, "*"):
		return parseNumberButton(opMul, inner[1:], label)
	case strings.HasPrefix(inner, "/"):
		return parseNumberButton(opDiv, inner[1:], label)
	case strings.Contains(inner, "->"):
		return parseReplaceButton(inner, label)
	default:
		return parseNumberButton(opAppend, inner, label)
	}
}

// parseNumberButton builds a one-number Button from its digits.
// Example: parseNumberButton(opDiv, "3", "[/3]") == Button{opDiv, 3, 0}.
func parseNumberButton(operation Operation, digits string, label string) (Button, error) {
	number, err := strconv.Atoi(digits)
	if err != nil {
		return Button{}, fmt.Errorf("button %q: want a number, got %q: %w", label, digits, err)
	}
	return Button{operation: operation, number: number}, nil
}

// parseReplaceButton builds a replace Button from "A->B".
// Example: parseReplaceButton("0->4", "[0->4]") == Button{opReplace, 0, 4}.
func parseReplaceButton(inner string, label string) (Button, error) {
	fromText, toText, _ := strings.Cut(inner, "->")
	from, err := strconv.Atoi(fromText)
	if err != nil {
		return Button{}, fmt.Errorf("button %q: want A->B with numbers, got A=%q: %w", label, fromText, err)
	}
	to, err := strconv.Atoi(toText)
	if err != nil {
		return Button{}, fmt.Errorf("button %q: want A->B with numbers, got B=%q: %w", label, toText, err)
	}
	return Button{operation: opReplace, number: from, replacer: to}, nil
}

// press returns the screen value after pushing button once on value.
// Example: press(123, Button{operation: opOct}) == 173.
func press(value int, button Button) int {
	switch button.operation {
	case opMul:
		return value * button.number
	case opDiv:
		return value / button.number
	case opBksp:
		return value / 10
	case opOct:
		return digitsToInt(strconv.FormatInt(int64(value), 8))
	case opReplace:
		from, to := strconv.Itoa(button.number), strconv.Itoa(button.replacer)
		return digitsToInt(strings.ReplaceAll(strconv.Itoa(value), from, to))
	default: // opAppend; Atoi("03") == 3 covers the screen-shows-0 rule
		return digitsToInt(strconv.Itoa(value) + strconv.Itoa(button.number))
	}
}

// digitsToInt reads screen digits back as a number. The text is always
// built from digits, so a failure means overflow: stop loudly.
// Example: digitsToInt("033") == 33.
func digitsToInt(digits string) int {
	number, err := strconv.Atoi(digits)
	if err != nil {
		panic(fmt.Sprintf("screen digits %q: want a number that fits in int: %v", digits, err))
	}
	return number
}

// reachableValues returns every value the screen can show after at most
// maxPresses presses, starting from 0; a press whose result exceeds maxValue
// does nothing. Each round presses every button only on values first found in
// the previous round, so no value is explored twice; it stops early once a
// round finds nothing new.
// Example: reachableValues([]Button{{operation: opAppend, number: 9}}, 3, 99)
// == {0, 9, 99}.
func reachableValues(buttons []Button, maxPresses int, maxValue int) map[int]bool {
	seen := map[int]bool{0: true}
	current := []int{0}
	for round := 0; round < maxPresses && len(current) > 0; round++ {
		current = pressRound(current, buttons, seen, maxValue)
	}
	return seen
}

// pressRound pushes every button on every value in current, marks new
// results in seen, and returns only the new ones (the next round's current).
// A result above maxValue is skipped: the button "does nothing", leaving a
// value already in seen.
// Example: pressRound([]int{9}, []Button{{operation: opBksp}}, seen, 9999)
// == [0] only if 0 is not yet in seen.
func pressRound(current []int, buttons []Button, seen map[int]bool, maxValue int) []int {
	var next []int
	for _, value := range current {
		for _, button := range buttons {
			result := press(value, button)
			if result > maxValue || seen[result] {
				continue
			}
			seen[result] = true
			next = append(next, result)
		}
	}
	return next
}

// sumValues adds up the distinct values of a set.
// Example: sumValues(map[int]bool{0: true, 9: true}) == 9.
func sumValues(values map[int]bool) int {
	total := 0
	for value := range values {
		total += value
	}
	return total
}

// readButtons parses every bracketed label in the file at path.
// Example: readButtons("day5/example.txt") returns 6 buttons.
func readButtons(path string) ([]Button, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var buttons []Button
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		for _, label := range strings.Fields(scanner.Text()) {
			button, err := parseButton(label)
			if err != nil {
				return nil, err
			}
			buttons = append(buttons, button)
		}
	}
	return buttons, scanner.Err()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: go run ./day5 <input-file>\n")
		os.Exit(1)
	}
	buttons, err := readButtons(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Part 1:", sumValues(reachableValues(buttons, 3, math.MaxInt)))
	fmt.Println("Part 2:", sumValues(reachableValues(buttons, math.MaxInt, 9999)))
}
