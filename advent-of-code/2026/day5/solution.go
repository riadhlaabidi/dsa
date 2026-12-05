package main

import (
	"aoc/util"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

type OperationType int

const (
	Append OperationType = iota
	Division
	Mutliplication
	Octal
	Replace
	Remove
)

type Operation struct {
	Operand       int
	SecondOperand int
	Type          OperationType
}

type State struct {
	Display int
	Presses int
}

func execute(n int, op Operation) int {
	switch op.Type {
	case Append:
		n = n*10 + op.Operand
	case Division:
		n /= op.Operand
	case Mutliplication:
		n *= op.Operand
	case Octal:
		o := strconv.FormatInt(int64(n), 8)
		n = util.GetInt(o)
	case Replace:
		s := strconv.FormatInt(int64(n), 10)
		o1 := strconv.FormatInt(int64(op.Operand), 10)
		o2 := strconv.FormatInt(int64(op.SecondOperand), 10)
		replaced := strings.ReplaceAll(s, o1, o2)
		n = util.GetInt(replaced)
	case Remove:
		n /= 10
	}

	return n
}

func compile(o string) Operation {
	first := o[0]

	if first == '*' {
		return Operation{util.GetInt(o[1:]), 0, Mutliplication}
	} else if first == '/' {
		return Operation{util.GetInt(o[1:]), 0, Division}
	} else if first == 'b' {
		return Operation{0, 0, Remove}
	} else if first == 'o' {
		return Operation{0, 0, Octal}
	} else if i := strings.IndexByte(o, '-'); i != -1 {
		return Operation{util.GetInt(o[:i]), util.GetInt(o[i+2:]), Replace}
	} else {
		return Operation{util.GetInt(o), 0, Append}
	}
}

func walkPresses(operations []Operation, maxPresses int) int64 {
	queue := []State{{0, 0}}
	seen := map[int]struct{}{
		0: {},
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.Presses == maxPresses {
			continue
		}

		for _, operation := range operations {
			nextDisplay := execute(current.Display, operation)

			if _, exists := seen[nextDisplay]; exists {
				continue
			}

			seen[nextDisplay] = struct{}{}
			queue = append(queue, State{nextDisplay, current.Presses + 1})
		}
	}

	sum := int64(0)

	for k := range seen {
		sum += int64(k)
	}

	return sum
}

func readOperations(line []byte) []Operation {
	operations := make([]Operation, 0)
	strs := bytes.Split(line, []byte{' '})
	for _, str := range strs {
		operation := compile(string(str[1 : len(str)-1]))
		operations = append(operations, operation)
	}
	return operations
}

func walkFree(operations []Operation) int64 {
	queue := []int{0}
	seen := map[int]struct{}{
		0: {},
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, operation := range operations {
			nextDisplay := execute(current, operation)

			if nextDisplay > 9999 {
				continue
			}

			if _, exists := seen[nextDisplay]; exists {
				continue
			}

			seen[nextDisplay] = struct{}{}
			queue = append(queue, nextDisplay)
		}
	}

	sum := int64(0)

	for k := range seen {
		sum += int64(k)
	}

	return sum
}

func solvePartI(lines [][]byte) {
	operations := readOperations(lines[0])
	ans := walkPresses(operations, 3)
	fmt.Printf("Part 1: %v\n", ans)
}

func solvePartII(lines [][]byte) {
	operations := readOperations(lines[0])
	ans := walkFree(operations)
	fmt.Printf("Part 2: %v\n", ans)
}

func main() {
	testLines := util.ReadInput("test_input")
	inputLines := util.ReadInput("input")
	fmt.Printf("---- Day 5 Test ----\n")
	solvePartI(testLines)  // 4268
	solvePartII(testLines) // 35332647
	fmt.Printf("---- Day 5 Input ----\n")
	solvePartI(inputLines)  // 25836
	solvePartII(inputLines) // 38417765
}
