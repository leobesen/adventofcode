# Day 4 Part 1: Recipe

## Idea

The printer repeats `k` instructions. Each barcode position `i` is printed by
instruction **slot** `i % k`. A slot is one instruction, so it prints one color.

`k` works if **all known letters in the same slot are equal** (`?` is ignored).

Answer for a barcode = the smallest `k` that works.
Puzzle answer = sum of those minimums over all lines.

## Steps

1. Read the input file line by line (same as Day 3). Each line is one barcode.
2. For each barcode, find its minimum `k`:
   1. Try `k` from `1` up to `len(barcode)` (inclusive; `k == len` always works).
   2. For each `k`, make a fresh slice of `k` bytes (zero value `0` = "empty slot").
   3. Walk every position `i` of the barcode:
      - `slot = i % k`
      - letter is `?` -> skip
      - slot is empty -> store the letter
      - slot holds a different letter -> conflict, this `k` fails, try the next `k`
   4. The first `k` with no conflict is the answer; stop searching.
3. Add each barcode's minimum `k` to a total.
4. Print the total.

## Check

`example.txt` -> per line `3, 2, 5, 4, 1, 1` -> total **16**.

Run from `2026/`: `go run ./day4 day4/example.txt`

## Go notes

- `s[i]` is a `byte`; compare with `'?'` (single quotes).
- `make([]byte, k)` creates `k` zeroed bytes.
- Labeled `continue outer` jumps to the next `k` on a conflict.
