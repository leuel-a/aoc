package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getMainfold(row []string) int {
	for index, char := range row {
		if char == "S" {
			return index
		}
	}
	return -1
}

func inBoundMainfold(grid [][]string, row, col int) bool {
	return (row >= 0 && row < len(grid)) && (col >= 0 && col < len(grid[0]))
}

func traceBeam(grid [][]string, start int) int {
	splitCount := 0
	queue := [][2]int{{0, start}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		row, col := curr[0], curr[1]
		if inBoundMainfold(grid, row+1, col) == false {
			continue
		}

		if grid[row+1][col] == "^" {
			if col-1 < 0 || col+1 >= len(grid[0]) {
				continue
			}

			grid[row+1][col-1] = "|"
			grid[row+1][col+1] = "|"

			queue = append(queue, [2]int{row + 1, col - 1})
			queue = append(queue, [2]int{row + 1, col + 1})
			splitCount++
		} else {
			grid[row+1][col] = "|"
			queue = append(queue, [2]int{row + 1, col})
		}
	}
	for index, row := range grid {
		fmt.Printf("Row: %d\t %v\n", index, row)
	}
	return splitCount
}

func main() {
	file, _ := os.Open("input.txt")
	scanner := bufio.NewScanner(file)

	start := -1
	var grid [][]string
	for scanner.Scan() {
		text := scanner.Text()
		row := strings.Split(text, "")
		if start == -1 {
			start = getMainfold(row)
		}
		grid = append(grid, row)
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Something went wrong while trying to read the file")
		os.Exit(1)
	}

	fmt.Printf("Initial Point: (0, %d); Value: %s\n", start, grid[0][start])
	result := traceBeam(grid, start)
	fmt.Printf("Result: %v\n", result)

	defer file.Close()
}
