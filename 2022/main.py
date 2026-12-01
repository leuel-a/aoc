#!/usr/bin/env python3
"""
Advent Of Code[2022] - Day 3

Problem Link: https://adventofcode.com/2022/day/3
Difficulty: Easy
"""

INPUT_FILE = "input.txt"


def solutionPartOne():
    count = 0

    with open(INPUT_FILE, "r") as file:
        for line in file:
            [a, b] = line.split(",")
            a_0, a_1 = [int(value) for value in a.split("-")]
            b_0, b_1 = [int(value) for value in b.split("-")]

            if (a_0 <= b_0 and a_1 >= b_1) or (a_0 >= b_0 and a_1 <= b_1):
                count += 1

    return count


def solutionPartTwo():
    count = 0

    with open(INPUT_FILE, "r") as file:
        for line in file:
            [a, b] = line.rstrip().split(",")
            a_0, a_1 = [int(value) for value in a.split("-")]
            b_0, b_1 = [int(value) for value in b.split("-")]

            if a_1 >= b_1:
                if a_0 <= b_0 or a_0 >= b_0:
                    count += 1
            elif a_1 <= b_1:
                if a_1 >= b_0:
                    count += 1
            # print(line.rstrip(), count, '\n')
    return count


def main():
    # print(solutionPartOne())
    print(solutionPartTwo())


if __name__ == "__main__":
    main()
