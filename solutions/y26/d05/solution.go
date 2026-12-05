package main

import (
	"fmt"
	"strconv"
	"strings"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "05"

func part1(path string) {
	buttons := getButtons(path)

	nums := map[int]int{}
	for _, a := range buttons {
		for _, b := range buttons {
			for _, c := range buttons {
				display := press(a, 0)
				display = press(b, display)
				display = press(c, display)
				nums[display] += 1
			}
		}
	}

	sum := 0
	for key := range nums {
		sum += key
	}

	fmt.Println("part1: ", sum)
}

func part2(path string) {
	buttons := getButtons(path)

	visited := map[int]bool{0: true}
	queue := []int{0}

	for len(queue) > 0 {
		display := queue[0]
		queue = queue[1:]

		for _, btn := range buttons {
			next := press(btn, display)
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	sum := 0
	for key := range visited {
		sum += key
	}

	fmt.Println("part2: ", sum)
}

func press(btn string, in int) (out int) {
	switch {
	case strings.HasPrefix(btn, "*"):
		out = in * util.ParseInt(btn[1:])
	case strings.HasPrefix(btn, "/"):
		out = in / util.ParseInt(btn[1:])
	case strings.Contains(btn, "->"):
		out = util.ParseInt(strings.ReplaceAll(strconv.Itoa(in), btn[0:1], btn[3:4]))
	case btn == "oct":
		out = util.ParseInt(strconv.FormatInt(int64(in), 8))
	case btn == "bksp":
		out = in / 10
	case btn == "noop":
		out = in
	default:
		out = in*10 + util.ParseInt(btn)
	}

	if out > 9999 {
		return in
	}

	return out
}

func getButtons(path string) []string {
	input := strings.TrimSpace(util.ToString(path))
	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")
	return strings.Split(input, " ")
}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	part1(util.InputPath(YEAR, DAY))
	// part2(util.ExamplePath(YEAR, DAY))
	part2(util.InputPath(YEAR, DAY))
}
