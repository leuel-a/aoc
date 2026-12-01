package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func checkPassword(minStr, maxStr, value, password string) bool {
	minValue, _ := strconv.Atoi(minStr)
	maxValue, _ := strconv.Atoi(maxStr)

	count := 0
	for _, char := range password {
		if string(char) == value {
			count++
		}
	}
	return count >= minValue && count <= maxValue
}

func checkFunkyPassword(minStr, maxStr, value, password string) bool {
	minValue, _ := strconv.Atoi(minStr)
	maxValue, _ := strconv.Atoi(maxStr)

	isValid := true
	if string(password[minValue-1]) == value && string(password[maxValue-1]) == value {
		isValid = false
	} else if string(password[minValue-1]) != value && string(password[maxValue-1]) != value {
		isValid = false
	}

	return isValid
}

func DayTwoPartOneSolution() int {
	file, _ := os.Open("./input.txt")
	scanner := bufio.NewScanner(file)

	validPasswords := 0
	for scanner.Scan() {
		text := scanner.Text()
		expression := regexp.MustCompile(`(\d+)-(\d+) ([a-z]): ([a-z]+)`)
		matches := expression.FindStringSubmatch(text)

		if len(matches) == 5 && checkPassword(matches[1], matches[2], matches[3], matches[4]) {
			validPasswords++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("[ERROR] something went wrong while reading the input file: %v\n", err)
	}
	return validPasswords
}

func DayTwoPartTwoSolution() int {
	file, _ := os.Open("./input.txt")
	scanner := bufio.NewScanner(file)

	validPasswords := 0
	for scanner.Scan() {
		text := scanner.Text()
		expression := regexp.MustCompile(`(\d+)-(\d+) ([a-z]): ([a-z]+)`)
		matches := expression.FindStringSubmatch(text)

		if len(matches) == 5 && checkFunkyPassword(matches[1], matches[2], matches[3], matches[4]) {
			validPasswords++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("[ERROR] something went wrong while reading the input file: %v\n", err)
	}
	return validPasswords
}

func main() {
	fmt.Printf("Result\n\tPart One: %d\n\tPart Two: %d\n", DayTwoPartOneSolution(), DayTwoPartTwoSolution())
}
