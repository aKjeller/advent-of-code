package main

import (
	"fmt"
	"strings"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "02"

func part1(path string) {
	program := strings.TrimSpace(util.ToString(path))
	waypoints := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	pos := 0
	for _, op := range program {
		pos += 1
		for waypoints[pos%6] != op {
			pos += 1
		}
	}

	fmt.Println("part1: ", pos)
}

func part2(path string) {
	program := strings.TrimSpace(util.ToString(path))
	fmt.Println("part2: ", (len(program)-5)*6+5*5)
}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	part1(util.InputPath(YEAR, DAY))
	// part2(util.ExamplePath(YEAR, DAY))
	part2(util.InputPath(YEAR, DAY))
}
