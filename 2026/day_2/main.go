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

func partOne() uint64 {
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

func main() {
	fmt.Printf("Part 1: %d\n", partOne())
}
