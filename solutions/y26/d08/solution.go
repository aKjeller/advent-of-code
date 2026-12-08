package main

import (
	"fmt"
	"math"
	"strings"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "08"

func both(path string) {
	input := util.ToStringSlice(path)
	seed := strings.Split(input[0], " ")[1]
	start := util.GetIntsFromString(input[1])[0]
	length := util.GetIntsFromString(input[2])[0]

	fmt.Println("part1:", solve([]rune(seed), start, length))
	fmt.Println("part2:", solve([]rune(seed), start+100000000000000, length))
}

func solve(seed []rune, start, length int) string {
	sb := strings.Builder{}
	for i := start; i < start+length; i++ {
		sb.WriteRune(getCharacter(seed, i))
	}
	return sb.String()
}

func getCharacter(base []rune, index int) rune {
	if index <= len(base) {
		return base[index-1]
	}

	i := index - len(base)
	x := (math.Sqrt(float64(i*8+1)) - 1) / 2
	step := int(math.Ceil(x))

	end := step * (step + 1) / 2
	offset := end - i

	return getCharacter(base, step+offset)
}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	both(util.InputPath(YEAR, DAY))
}
