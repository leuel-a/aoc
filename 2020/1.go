package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func DayOneSolutionPartOne() int {
	file, _ := os.Open("./input.txt")
	scanner := bufio.NewScanner(file)

	numbers := map[int]int{}
	for scanner.Scan() {
		text := scanner.Text()
		num, err := strconv.Atoi(text)
		if err != nil {
			fmt.Printf("[ERROR] Unable to parse line: %s\n", text)
			continue
		}

		numbers[num] = num
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("[ERROR] Something went wrong while trying to parse the file")
		return 1
	}

	var result = -1
	for number := range numbers {
		_, ok := numbers[int(math.Abs(float64(2020-number)))]
		if ok {
			result = number * (2020 - number)
		}
	}

	return result
}

func DayOneSolutionPartTwo() int {
	file, _ := os.Open("./input.txt")
	scanner := bufio.NewScanner(file)

	numbers := []int{}
	for scanner.Scan() {
		text := scanner.Text()
		num, err := strconv.Atoi(text)
		if err != nil {
			fmt.Printf("[ERROR] Unable to parse line: %s\n", text)
			continue
		}

		numbers = append(numbers, num)
	}

	for i := range numbers {
		for j := i + 1; j < len(numbers); j++ {
			// WON'T WORK UNLESS WE HAVE A GUARD RAIL FOR THIS
			if numbers[j]+numbers[i] > 2020 {
				continue
			}

			// WE NEED TO FIND k SUCH THAT numbers[i] + numbers[j] + numbers[k] = 2020
			target := int(math.Abs(float64(2020 - (numbers[j] + numbers[i]))))
			for k := 0; k < len(numbers); k++ {
				if k == i || k == j {
					continue
				}

				if numbers[k] == int(target) {
					return numbers[i] * numbers[j] * numbers[k]
				}
			}
		}
	}
	return 0
}
