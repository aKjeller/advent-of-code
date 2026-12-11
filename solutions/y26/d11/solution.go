package main

import (
	"fmt"
	"strings"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "11"

func part1(path string) {
	program := util.ToStringSlice(path)

	acc := 2026

	for _, line := range program {
		parts := strings.Split(line, " ")
		if len(parts) > 5 && parts[7] == ">" && acc <= util.ParseInt(parts[8]) {
			continue
		}
		if len(parts) > 5 && parts[7] == "<" && acc >= util.ParseInt(parts[8]) {
			continue
		}

		op := parts[3]
		if op == "+" {
			acc += util.ParseInt(parts[4])
		} else {
			acc = util.ParseInt(parts[2]) - acc
		}
	}

	fmt.Println("part1: ", acc)
}

func part2(path string) {
	program := util.ToStringSlice(path)
	fmt.Println("part2: ", len(program))
}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	part1(util.InputPath(YEAR, DAY))
	// part2(util.ExamplePath(YEAR, DAY))
	// part2(util.InputPath(YEAR, DAY))
}
