package main

import (
	"aoc/util"
	"fmt"
	"math"
)

func solvePartI(lines [][]byte) {
	ans := 1

	occurences := make([]int, 1000)
	for _, line := range lines {
		x := util.GetInt(string(line))
		occurences[x]++
	}

	for range 3 {
		maxIndex := 0
		for i, occ := range occurences {
			if occ > occurences[maxIndex] {
				maxIndex = i
			}
		}
		ans *= maxIndex
		occurences[maxIndex] = 0
	}

	fmt.Printf("Part 1: %v\n", ans)
}

func solvePartII(lines [][]byte) {
	ans := 1

	occurences := make([]int, 1000)
	for _, line := range lines {
		x := util.GetInt(string(line))
		occurences[x] += 1
	}

	for range 3 {
		minIndex := 0
		minOcc := math.MaxInt32
		for i, occ := range occurences {
			if occ < minOcc && occ > 0 {
				minOcc = occ
				minIndex = i
			}
		}
		ans *= minIndex
		occurences[minIndex] = 0
	}

	fmt.Printf("Part 2: %v\n", ans)
}

func main() {
	testLines := util.ReadInput("test_input")
	inputLines := util.ReadInput("input")
	fmt.Printf("---- Day 1 Test ----\n")
	solvePartI(testLines)  // 186276
	solvePartII(testLines) // 193050
	fmt.Printf("---- Day 1 Input ----\n")
	solvePartI(inputLines)  // 273992372
	solvePartII(inputLines) // 100606968
}
