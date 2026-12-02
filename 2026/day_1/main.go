package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func readInput() (map[uint64]uint64, error) {
	inputFilePath := "input.txt"
	file, err := os.Open(inputFilePath)
	if err != nil {
		return nil, err
	}

	counts := make(map[uint64]uint64)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			continue
		}

		key := uint64(num)
		if _, ok := counts[key]; !ok {
			counts[key] = 1
		} else {
			counts[key]++
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return counts, nil

}

func partOne() uint64 {
	counts, err := readInput()
	if err != nil {
		return 0
	}

	var countsArray [][2]uint64
	for num, count := range counts {
		countsArray = append(countsArray, [2]uint64{count, num})
	}

	compare := func(a, b [2]uint64) int {
		if a[0] == b[0] {
			return cmp.Compare(a[1], b[1])
		}
		return cmp.Compare(a[0], b[0])
	}

	slices.SortFunc(countsArray, compare)
	result := uint64(1)
	i := len(countsArray) - 1
	j := 0
	for i >= 0 && j < 3 {
		result *= countsArray[i][1]
		j++
		i--
	}

	return result
}

func partTwo() uint64 {
	counts, err := readInput()
	if err != nil {
		return 0
	}

	var countsArray [][2]uint64
	for num, count := range counts {
		countsArray = append(countsArray, [2]uint64{count, num})
	}

	compare := func(a, b [2]uint64) int {
		if a[0] == b[0] {
			return cmp.Compare(a[1], b[1])
		}
		return cmp.Compare(a[0], b[0])
	}

	slices.SortFunc(countsArray, compare)
	result := uint64(1)
	i := 0
	j := 0
	for i < len(countsArray) && j < 3 {
		result *= countsArray[i][1]
		i++
		j++
	}

	return result
}

func main() {
	fmt.Printf("Part 1: %d\nPart 2: %d\n", partOne(), partTwo())
}
