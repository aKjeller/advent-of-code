package main

import (
	"fmt"
	"strconv"
	"strings"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "22"
const DAY = "10"

func part1(path string) {
	input := util.ToStringSlice(path)
	xs := run(input)
	score := 0
	for i, x := range xs {
		if i%40 == 20 {
			score += i * x
		}

	}
	fmt.Printf("part1: %d\n", score)
}

func part2(path string) {
	input := util.ToStringSlice(path)
	xs := run(input)
	fmt.Print("part2:")

	for i, x := range xs[1:] {
		mod := i % 40
		if mod == 0 {
			fmt.Print("\n")
		}
		if mod >= x-1 && mod <= x+1 {
			fmt.Print("#")
		} else {
			fmt.Print(".")
		}
	}
}

func run(input []string) []int {
	xs := []int{1}

	x := 1
	pc := 0
	clock := 1

	var next string

	for pc < len(input) {
		xs = append(xs, x)
		clock += 1

		if next == "" {
			op := input[pc]
			if input[pc] != "noop" {
				next = op
				continue
			}
		} else {
			add, _ := strconv.Atoi(strings.Split(next, " ")[1])
			x += add
		}

		next = ""
		pc += 1
	}

	return xs
}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	part1(util.InputPath(YEAR, DAY))
	// part2(util.ExamplePath(YEAR, DAY))
	part2(util.InputPath(YEAR, DAY))
}
