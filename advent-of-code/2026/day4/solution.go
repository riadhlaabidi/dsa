package main

import (
	"aoc/util"
	"bytes"
	"fmt"
)

func solvePartI(lines [][]byte) {
	ans := 0

	for _, barcode := range lines {
		for instruction := 1; instruction <= len(barcode); instruction++ {
			p := make([]byte, instruction)
			valid := true

			for i, c := range barcode {
				if c == '?' {
					continue
				}

				j := i % instruction

				if p[j] == 0 {
					p[j] = c
				} else if p[j] != c {
					valid = false
					break
				}
			}

			if valid {
				ans += instruction
				break
			}
		}

	}

	fmt.Printf("Part 1: %v\n", ans)
}

func solvePartII(lines [][]byte) {
	ans := 0
	barcode := bytes.Join(lines, []byte{})

	for instruction := 1; instruction <= len(barcode); instruction++ {
		p := make([]byte, instruction)
		valid := true

		for i, c := range barcode {
			if c == '?' {
				continue
			}

			j := i % instruction

			if p[j] == 0 {
				p[j] = c
			} else if p[j] != c {
				valid = false
				break
			}
		}

		if valid {
			ans = instruction
			break
		}
	}

	fmt.Printf("Part 2: %v\n", ans)
}

func main() {
	testLines := util.ReadInput("test_input")
	inputLines := util.ReadInput("input")
	fmt.Printf("---- Day 4 Test ----\n")
	solvePartI(testLines)  // 16
	solvePartII(testLines) // 29
	fmt.Printf("---- Day 4 Input ----\n")
	solvePartI(inputLines)  // 8135
	solvePartII(inputLines) // 1782
}
