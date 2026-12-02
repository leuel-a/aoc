package main

import (
	"fmt"
	"os"
	"strings"
)

func readInput() []byte {
	data, _ := os.ReadFile("input.txt")
	return data
}

func PartOne() uint64 {
	input := readInput()
	indexes := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	instructions := []rune(strings.TrimRight(string(input), "\n"))

	i := 0
	var distance uint64 = 0
	for _, instruction := range instructions {
		j := indexes[instruction]
		if j <= i {
			distance += uint64((5 - i) + (j + 1))
		} else {
			distance += uint64(j - i)
		}
		i = j
	}

	return distance
}

func PartTwo() uint64 {
	input := readInput()
	indexes := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	totalCount := 0
	instructionCount := make([]int, len(indexes))
	for _, instruction := range []rune(string(input)) {
		if index, ok := indexes[instruction]; ok {
			totalCount++
			instructionCount[index]++
		}
	}

	i := 0 // initally in RED
	var distance uint64 = 0
	for totalCount > 0 {
		next := func(j int) int {
			if j-1 < 0 {
				return 5
			}
			return j - 1
		}

		j := i
		for ; ; j = next(j) {
			if instructionCount[j] != 0 {
				break
			}

		}

		if j <= i {
			distance += uint64((5 - i) + (j + 1))
		} else {
			distance += uint64(j - i)
		}

		instructionCount[j]--
		totalCount--
		i = j
	}
	return distance
}

func main() {
	fmt.Printf("Part 1: %d\tPart 2: %d\n", PartOne(), PartTwo())
}
