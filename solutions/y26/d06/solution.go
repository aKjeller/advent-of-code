package main

import (
	"fmt"
	"math"
	"slices"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "06"

type direction [2]int

var (
	NORTH direction = [2]int{-1, 0}
	SOUTH direction = [2]int{1, 0}
	WEST  direction = [2]int{0, -1}
	EAST  direction = [2]int{0, 1}
)

var directions = [4]direction{NORTH, SOUTH, WEST, EAST}

func both(path string, fixed []point, goal int) {
	input := util.ToStringSlice(path)

	rules := map[int][]int{}
	for _, l := range input {
		digits := util.GetIntsFromString(l)
		rules[digits[0]] = append(rules[digits[0]], digits[1:]...)
		for _, d := range digits[1:] {
			rules[d] = append(rules[d], digits[0])
		}

	}

	side := int(math.Sqrt(float64(len(rules))))

	grid := [][]int{}
	for range side {
		grid = append(grid, make([]int, side))
	}

	largest := 0
	for id := range rules {
		largest = max(largest, id)
	}

	offsetX, offsetY, _ := solve(grid, rules, fixed, make([]bool, largest+1))
	for x := range grid {
		for y := range grid[x] {
			if grid[x][y] == goal {
				fmt.Println("part1:", grid[side/2][side/2])
				fmt.Printf("part2: %d,%d\n", x+offsetX, y+offsetY)
			}
		}
	}

}

type point struct {
	x, y, id int
}

func solve(grid [][]int, rules map[int][]int, fixed []point, used []bool) (int, int, bool) {
	p, found := findEmpty(grid)

	fixedDone := []point{}
	for _, fix := range fixed {
		if used[fix.id] {
			fixedDone = append(fixedDone, fix)
		}
	}

	if len(fixedDone) > 1 {
		offsetX, offsetY := -1, -1
		for x := range grid {
			for y := range grid[x] {
				if grid[x][y] == fixedDone[0].id {
					offsetX, offsetY = fixedDone[0].x-x, fixedDone[0].y-y
				}
			}
		}

		for _, fix := range fixed {
			if !used[fix.id] {
				continue
			}

			if fix.x-offsetX >= len(grid) || fix.y-offsetY >= len(grid) || fix.x-offsetX < 0 || fix.y-offsetY < 0 {
				return 0, 0, false
			}
			if grid[fix.x-offsetX][fix.y-offsetY] != fix.id {
				return 0, 0, false
			}
		}

		if !found {
			return offsetX, offsetY, true
		}
	}

	ids := findIds(grid, rules, p, used)
	for _, id := range ids {
		grid[p.x][p.y] = id
		used[id] = true
		if x, y, ok := solve(grid, rules, fixed, used); ok {
			return x, y, ok
		}
		used[id] = false
		grid[p.x][p.y] = 0
	}

	return 0, 0, false
}

func findEmpty(grid [][]int) (point, bool) {
	for x := range grid {
		for y := range grid[x] {
			if grid[x][y] == 0 {
				return point{x, y, 0}, true
			}
		}
	}
	return point{0, 0, 0}, false
}

func findIds(grid [][]int, rules map[int][]int, p point, used []bool) []int {
	var ids []int

	// this is slow :(
	for id, digits := range rules {
		if used[id] {
			continue
		}

		works := true
		outside := 0
		for _, dir := range directions {
			x, y := p.x+dir[0], p.y+dir[1]
			if x < 0 || y < 0 || x >= len(grid) || y >= len(grid[x]) {
				outside += 1
				continue
			}
			if grid[x][y] != 0 && !slices.Contains(digits, grid[x][y]) {
				works = false
				break
			}
		}

		if !works {
			continue
		}

		if len(digits) != 4-outside {
			continue
		}

		ids = append(ids, id)
	}

	return ids
}

func main() {
	// both(util.ExamplePath(YEAR, DAY), []point{point{11, 20, 1}, point{10, 22, 2}, point{12, 20, 3}}, 7)
	both(util.InputPath(YEAR, DAY), []point{point{47, 30, 1}, point{29, 59, 2}, point{56, 35, 3}}, 2026)
}
