package main

import (
	"fmt"
	"strings"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "04"

func part1(path string) {
	input := util.ToStringSlice(path)

	score := 0
	for _, bc := range input {
		score += solve(bc)
	}

	fmt.Println("part1: ", score)
}

func part2(path string) {
	input := util.ToStringSlice(path)
	fmt.Println("part2: ", solve(strings.Join(input, "")))
}

func solve(bc string) int {
	for i := 1; i <= len(bc); i++ {
		pattern := make([]byte, i)
		works := true

		for j := range bc {
			if bc[j] == '?' {
				continue
			}

			mod := j % i
			if pattern[mod] != 0 && pattern[mod] != bc[j] {
				works = false
				break
			}
			pattern[mod] = bc[j]
		}

		if works {
			return i
		}
	}

	panic(bc)
}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	part1(util.InputPath(YEAR, DAY))
	// part2(util.ExamplePath(YEAR, DAY))
	part2(util.InputPath(YEAR, DAY))
}
