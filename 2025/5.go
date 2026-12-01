package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func ConvertToNumArray(input []string) ([]int, error) {
	var result = make([]int, len(input))

	for i, s := range input {
		num, err := strconv.Atoi(s)

		if err != nil {
			return nil, err
		}
		result[i] = num
	}
	return result, nil
}

func readInput() ([][]int, []int) {
	inputFile := "input.txt"
	file, _ := os.Open(inputFile)

	var ranges [][]int
	var queries []int
	scanRanges := true

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			scanRanges = false
			continue
		}

		if scanRanges {
			nums, _ := ConvertToNumArray(strings.Split(line, "-"))
			ranges = append(ranges, []int{nums[0], nums[1]})
		} else {
			num, _ := strconv.Atoi(line)
			queries = append(queries, num)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Something Went Wrong While Reading The Line")
		return nil, nil
	}
	return ranges, queries
}

func mergeRanges(ranges [][]int) [][]int {
	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i][0] < ranges[j][0]
	})

	merged := [][]int{ranges[0]}
	for _, curr := range ranges[1:] {
		last := merged[len(merged)-1]
		if curr[0] <= last[1] { // overlapping or adjacent
			if curr[1] > last[1] {
				last[1] = curr[1]
			}
		} else {
			merged = append(merged, curr)
		}
	}
	return merged
}

func firstPartSolution() int {
	ranges, queries := readInput()
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i][0] == ranges[j][0] {
			return ranges[i][1] < ranges[j][1]
		}
		return ranges[i][0] < ranges[j][0]
	})

	count := 0
	for _, query := range queries {
		for _, currRange := range ranges {
			if query >= currRange[0] && query <= currRange[1] {
				count++
				break
			}
		}
	}
	return count
}

func secondPartSolution() int {
	var ranges [][]int

	ranges, queries := readInput()
	ranges = mergeRanges(ranges)

	freshRanges := make([]int, len(ranges))
	for index := range freshRanges {
		freshRanges[index] = -1
	}

	for _, query := range queries {
		for index, currRange := range ranges {
			if query >= currRange[0] && query <= currRange[1] {
				freshRanges[index] = 1
			}
		}
	}

	count := 0
	for index, value := range freshRanges {
		if value != -1 {
			count += ranges[index][1] - ranges[index][0] + 1
		}
	}
	return count
}

// func run() {
// 	fmt.Printf("Result\n\tFirst Part Solution: %v\n\tSecond Part Solution: %v\n", firstPartSolution(), secondPartSolution())
// }
