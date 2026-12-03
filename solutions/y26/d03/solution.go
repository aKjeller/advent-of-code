package main

import (
	"fmt"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "03"

func part1(path string) {
	grid := util.ToGrid(path)

	squares := 0
	for i, row := range grid {
		for j := range row {
			if !isTree(grid, i, j) {
				continue
			}
			for k := 1; k < len(row)-j; k++ {
				if isTree(grid, i, j+k) && isTree(grid, i+k, j) && isTree(grid, i+k, j+k) {
					squares += 1
				}
			}
		}
	}

	fmt.Println("part1: ", squares)
}

func part2(path string) {
	grid := util.ToGrid(path)

	squares := 0
	for i, row := range grid {
		for j := range row {
			if !isTree(grid, i, j) {
				continue
			}
			for a := 0; a < len(row)-j; a++ {
				for b := 0; b < len(grid)-i; b++ {
					if a+b == 0 {
						continue
					}
					if isTree(grid, i+b, j+a) && isTree(grid, i+b+a, j+a-b) && isTree(grid, i+b+a-b, j+a-b-a) {
						squares += 1
					}
				}
			}
		}
	}

	fmt.Println("part2: ", squares)
}

func isTree(grid [][]uint8, i, j int) bool {
	if i < 0 || j < 0 {
		return false

	}
	if i < len(grid) && j < len(grid[i]) {
		return grid[i][j] == '#'
	}
	return false
}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	part1(util.InputPath(YEAR, DAY))
	part2(util.ExamplePath(YEAR, DAY))
	// part2(util.InputPath(YEAR, DAY))
}
