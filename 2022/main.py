#!/usr/bin/env python3
"""
Advent Of Code[2022] - Day 3

Problem Link: https://adventofcode.com/2022/day/3
Difficulty: Easy
"""

INPUT_FILE = "input.txt"


def convert_character(value: str):
    return (
        ord(value) - ord("a") + 1
        if ord(value) >= ord("a")
        else ord(value) - ord("A") + 27
    )


def solutionPartOne():
    result = 0
    with open(INPUT_FILE, "r") as file:
        for line in file.read().strip("\n").split("\n"):
            common = set()
            first_half = line[: len(line) // 2]
            second_half = line[len(line) // 2 :]

            for char in first_half:
                common.add(convert_character(char))

            seen = set()
            for char in second_half:
                if convert_character(char) in common and char not in seen:
                    result += convert_character(char)
                    seen.add(char)
    return result


def solutionPartTwo():
    with open(INPUT_FILE, "r") as file:
        result = 0
        lines = file.read().strip("\n").splitlines()

        i, j = 0, 2
        characters = set()
        first, second, third = set(), set(), set()
        while j < len(lines):
            for char in lines[i]:
                first.add(convert_character(char))
                characters.add(char)

            for char in lines[i + 1]:
                second.add(convert_character(char))
                characters.add(char)

            for char in lines[i + 2]:
                third.add(convert_character(char))
                characters.add(char)

            for char in characters:
                value = convert_character(char)
                if value in first and value in second and value in third:
                    result += value
                    break

            characters.clear()
            first.clear()
            second.clear()
            third.clear()

            i += 3
            j += 3
    return result


def main():
    print("Advent of Code - 2022 - Day 3 Solution")
    print(f"\tPart One Solution: {solutionPartOne()}")
    print(f"\tPart Two Solution: {solutionPartTwo()}")


if __name__ == "__main__":
    main()
