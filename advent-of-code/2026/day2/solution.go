package main

import (
	"aoc/util"
	"fmt"
)

var colorMap = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func distance(source byte, destination byte) int {
	d := colorMap[destination] - colorMap[source]
	if d <= 0 {
		return d + 6
	}
	return d
}

func solvePartI(lines [][]byte) {
	ans := 0

	for _, line := range lines {
		prevPosition := byte('r')
		for _, destination := range line {
			ans += distance(prevPosition, destination)
			prevPosition = destination
		}
	}

	fmt.Printf("Part 1: %v\n", ans)
}

func solvePartII(lines [][]byte) {
	ans := 0
	occ := make(map[byte]int, 6)

	for _, line := range lines {
		for _, destination := range line {
			occ[destination]++
		}
	}

	cOrdered := [6]byte{'r', 'v', 'b', 'g', 'y', 'o'}
	prevPosition := byte('r')

	for _, destination := range cOrdered {
		if occ[destination] == 0 {
			continue
		}

		ans += distance(prevPosition, destination)
		ans += 6 * (occ[destination] - 1)
		prevPosition = destination
	}

	fmt.Printf("Part 2: %v\n", ans)
}

func main() {
	testLines := util.ReadInput("test_input")
	inputLines := util.ReadInput("input")
	fmt.Printf("---- Day 2 Test ----\n")
	solvePartI(testLines)  // 16
	solvePartII(testLines) // 25
	fmt.Printf("---- Day 2 Input ----\n")
	solvePartI(inputLines)  // 3270
	solvePartII(inputLines) // 5431
}
