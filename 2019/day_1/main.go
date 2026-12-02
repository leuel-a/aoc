package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func getFuelConsumption(mass float64) int64 {
	return int64(math.Floor(mass/3)) - 2
}

func readInput() ([]float64, error) {
	file, err := os.Open("input.txt")
	if err != nil {
		return nil, err
	}

	masses := []float64{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		mass, err := strconv.ParseFloat(scanner.Text(), 64)
		if err == nil {
			masses = append(masses, mass)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return masses, nil
}

func PartOne() int64 {
	input, err := readInput()
	if err != nil {
		panic(err)
	}

	var result int64 = 0
	for _, mass := range input {
		result += getFuelConsumption(mass)
	}

	return result
}

func PartTwo() int64 {
	input, err := readInput()
	if err != nil {
		panic(err)
	}

	var result int64 = 0
	for _, mass := range input {
		for mass > 0 {
			if getFuelConsumption(mass) > 0 {
				fuelConsumption := getFuelConsumption(mass)

				result += fuelConsumption
				mass = float64(fuelConsumption)
			} else {
				mass = 0
			}
		}
	}

	return result
}

func main() {
	fmt.Printf("Part 1: %d\tPart 2: %d\n", PartOne(), PartTwo())
}
