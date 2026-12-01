package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func readHomework() [][]string {
	inputFile := "input.txt"

	file, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("[Error] unable to read file: %v\n", err)
		return nil
	}

	content := strings.Split(strings.TrimSpace(string(file)), "\n")

	var contentSplitted [][]string
	for _, line := range content {
		contentSplitted = append(contentSplitted, strings.Fields(line))
	}
	return contentSplitted
}

func firstPartSolutionDaySix() int {
	content := readHomework()

	result := 0
	var numbers []int
	for j := 0; j < len(content[0]); j++ {
		numbers = nil
		for i := range content {
			if i == len(content)-1 {
				operation := string(content[i][j])
				curr := 0

				switch operation {
				case "+":
					for _, number := range numbers {
						curr += number
					}
				case "*":
					curr = 1
					for _, number := range numbers {
						curr *= number
					}
				default:
					fmt.Printf("[Error] unable to identify operation %v\n", operation)
				}

				result += curr
			} else {
				// fmt.Printf("Content Splited[i]: %v\n", content[i])
				// fmt.Printf("Current Value: %v, [%v, %v]\n", content[i][j], i, j)
				// fmt.Println()

				value, err := strconv.Atoi(content[i][j])
				if err != nil {
					fmt.Printf("[Error] unable to parse current value: %v\n", content[i][j])
					continue
				}

				numbers = append(numbers, value)
			}
		}
	}
	return result
}

func secondPartSolutionDaySix() int {
	file, _ := os.ReadFile("input.txt")
	content := strings.Trim(string(file), "\n")
	lines := strings.Split(content, "\n")

	expression := `(\s*\d+\s*)\s(\s*\d+\s*)\s(\s*\d+\s*)\s(\s*\d+\s*)`
	re := regexp.MustCompile(expression)

	var numbers [][]string
	var operations []string
	for index, line := range lines {
		if index != len(lines)-1 {
			if match := re.FindStringSubmatch(line); match != nil {
				// fmt.Printf("Match: %v\n", match[1:])
				numbers = append(numbers, match[1:])
			}
		} else {
			operations = strings.Fields(line)
		}
	}

	// fmt.Printf("Number: %v\nOperations: %v\n\n", numbers, operations)
	for _, number := range numbers {
		fmt.Printf("Numbers: %v\n", number)
	}

	var result = 0
	var operands []int
	for j := 0; j < len(numbers[0]); j++ {
		var runes []rune
		var stopIteration = false

		operands = []int{}
		for k := 0; ; k++ {
			for i := 0; i < len(numbers); i++ {
				if k >= len(numbers[i][j]) {
					stopIteration = true
					break
				}
				runes = append(runes, rune(numbers[i][j][k]))
			}

			if stopIteration {
				break
			}

			currString := strings.TrimSpace(string(runes))
			currNumber, _ := strconv.Atoi(string(currString))

			operands = append(operands, currNumber)

			runes = nil
		}

		curr := 0
		operator := operations[j]
		switch operator {
		case "+":
			for _, operand := range operands {
				curr += operand
			}
		case "*":
			curr = 1
			for _, operand := range operands {
				curr *= operand
			}
		default:
			fmt.Printf("[Error] unable to identify operation %v\n", operator)
		}

		fmt.Printf("Current: %v, Result: %v, Operands: %v, Operation: %v\n", curr, result, operands, operator)
		result += curr
	}
	return result
}
