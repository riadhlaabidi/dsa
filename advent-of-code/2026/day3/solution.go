package main

import (
	"aoc/util"
	"cmp"
	"fmt"
	"slices"
)

func solvePartI(grid [][]byte) {
	ans := 0
	n := len(grid)

	for r, line := range grid[:n-1] {
		trees := make([]int, 0)

		for c := range line {
			if grid[r][c] == '#' {
				trees = append(trees, c)
			}
		}

		if len(trees) < 2 {
			continue
		}

		for i, c1 := range trees {
			for _, c2 := range trees[i+1:] {
				distance := c2 - c1
				bottomRow := r + distance
				if bottomRow >= n {
					continue
				}
				if grid[bottomRow][c1] == '#' && grid[bottomRow][c2] == '#' {
					ans++
				}
			}
		}
	}

	fmt.Printf("Part 1: %v\n", ans)
}

type Point struct {
	R int
	C int
}

type Square [4]Point

func hasTree(grid [][]byte, point Point) bool {
	return point.R >= 0 &&
		point.R < len(grid) &&
		point.C >= 0 &&
		point.C < len(grid[0]) &&
		grid[point.R][point.C] == '#'
}

func canonicalSquare(s Square) Square {
	slices.SortFunc(s[:], func(i, j Point) int {
		if res := cmp.Compare(i.R, j.R); res != 0 {
			return res
		}
		return cmp.Compare(i.C, j.C)
	})

	return s
}

func solvePartII(grid [][]byte) {
	n := len(grid)
	m := len(grid[0])

	trees := make([]Point, 0)
	squares := make(map[Square]struct{}, 0)

	for r := range n {
		for c := range m {
			if grid[r][c] == '#' {
				trees = append(trees, Point{r, c})
			}
		}
	}

	for i := range len(trees) {
		for j := i + 1; j < len(trees); j++ {
			a := trees[i]
			b := trees[j]

			dr := b.R - a.R
			dc := b.C - a.C

			// rotation cw
			c := Point{a.R + dc, a.C - dr}
			d := Point{b.R + dc, b.C - dr}

			if hasTree(grid, c) && hasTree(grid, d) {
				s := canonicalSquare(Square{a, b, c, d})
				squares[s] = struct{}{}
			}
		}
	}

	fmt.Printf("Part 2: %v\n", len(squares))
}

func main() {
	testLines := util.ReadInput("test_input")
	inputLines := util.ReadInput("input")
	fmt.Printf("---- Day 3 Test ----\n")
	solvePartI(testLines)  // 5
	solvePartII(testLines) // 6
	fmt.Printf("---- Day 3 Input ----\n")
	solvePartI(inputLines)  // 347
	solvePartII(inputLines) // 1579
}
