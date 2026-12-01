package main

import (
	"cmp"
	"fmt"
	"slices"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "01"

type val struct {
	n int
	c int
}

func both(path string) {
	input := util.ToIntSlice(path)

	m := map[int]int{}
	for _, v := range input {
		m[*v] += 1
	}

	var vals []val
	for k, v := range m {
		vals = append(vals, val{k, v})
	}

	slices.SortFunc(vals, func(a, b val) int {
		return cmp.Compare(a.c, b.c)
	})

	part1 := vals[len(vals)-1].n * vals[len(vals)-2].n * vals[len(vals)-3].n
	fmt.Println("part1: ", part1)

	part2 := vals[0].n * vals[1].n * vals[2].n
	fmt.Println("part2: ", part2)
}

func main() {
	// both(util.ExamplePath(YEAR, DAY))
	both(util.InputPath(YEAR, DAY))
}
