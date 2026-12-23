package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	HALT_CODE           int64 = 99
	ADDITION_CODE       int64 = 1
	MULTIPLICATION_CODE int64 = 2

	// PartTwo
	TARGET_VALUE int64 = 19690720
)

func PartOne() {
	// 1 -- Addition, 2 -- Multiplication, 99 -- Halt Program
	bytes, _ := os.ReadFile("input.txt")
	content := strings.Split(strings.TrimRight(string(bytes), "\n"), ",")

	N := len(content)
	intCodes := make([]int64, N)
	for i, val := range content {
		if intVal, err := strconv.Atoi(string(val)); err == nil {
			intCodes[i] = int64(intVal)
		}
	}

	intCodes[1] = 12
	intCodes[2] = 2

	for i := 0; i < N; {
		switch intCodes[i] {
		case ADDITION_CODE:
			intCodes[intCodes[i+3]] = intCodes[intCodes[i+1]] + intCodes[intCodes[i+2]]
			i += 4
		case MULTIPLICATION_CODE:
			intCodes[intCodes[i+3]] = intCodes[intCodes[i+1]] * intCodes[intCodes[i+2]]
			i += 4
		case HALT_CODE:
			goto Exit
		default:
			goto Exit
		}
	}

Exit:

	fmt.Printf("Part One: %d\n", intCodes[0])
}

func RunProgram(codes []int64) int64 {
	N := len(codes)
	for i := 0; i < N; {
		switch codes[i] {
		case ADDITION_CODE:
			codes[codes[i+3]] = codes[codes[i+1]] + codes[codes[i+2]]
			i += 4
		case MULTIPLICATION_CODE:
			codes[codes[i+3]] = codes[codes[i+1]] * codes[codes[i+2]]
			i += 4
		case HALT_CODE:
			goto Exit
		default:
			goto Exit
		}
	}
Exit:
	return codes[0]
}

func PartTwo() {
	bytes, _ := os.ReadFile("input.txt")
	content := strings.Split(strings.TrimRight(string(bytes), "\n"), ",")

	N := len(content)
	memory := make([]int64, N)
	for i, value := range content {
		if intValue, err := strconv.Atoi(value); err == nil {
			memory[i] = int64(intValue)
		}
	}

	copyMemory := func() []int64 {
		cleanMemory := make([]int64, N)
		if M := copy(cleanMemory, memory); M == N {
			return cleanMemory
		}
		return nil
	}

	for i := range 100 {
		for j := range 100 {
			if newMemory := copyMemory(); newMemory != nil {
				newMemory[1] = int64(i)
				newMemory[2] = int64(j)
				if output := RunProgram(newMemory); output == TARGET_VALUE {
					fmt.Printf("Part Two: %d\n", 100*i+j)
					goto Finished
				}
			}
		}
	}

Finished:
}
func main() {
	PartOne()
	PartTwo()
}
