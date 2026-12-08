package main

import (
	"fmt"
	"slices"
	"strings"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "08"

func part1(path string) {
	input := util.ToStringSlice(path)
	seed := strings.Split(input[0], " ")[1]
	start := util.GetIntsFromString(input[1])[0]
	length := util.GetIntsFromString(input[2])[0]

	for c := 1; len(seed) <= start+length; c++ {
		app := seed[c-1 : c-1+c]
		r := []rune(app)
		slices.Reverse(r)
		seed += string(r)
	}

	fmt.Println("part1:", seed[start-1:start-1+length])
}
func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	part1(util.InputPath(YEAR, DAY))
	// part2(util.ExamplePath(YEAR, DAY))
	// part2(util.InputPath(YEAR, DAY))
}
