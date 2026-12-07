package main

import (
	"fmt"
	"regexp"
	"strings"

	util "github.com/aKjeller/advent-of-code/utilities/go"
)

const YEAR = "26"
const DAY = "07"

type point struct {
	x, y int
}

var (
	reAt      = regexp.MustCompile(`is at (\d+),(\d+)`)
	reFrom    = regexp.MustCompile(`is ([-+]\d+),([-+]\d+) from (\w+)`)
	reBetween = regexp.MustCompile(`is between (\w+) and (\w+)`)
)

func part1(path string) {
	input := util.ToStringSlice(path)

	points := map[string][]string{}
	for _, line := range input {
		s := strings.SplitN(line, " ", 2)
		points[s[0]] = append(points[s[0]], s[1])
	}

	fmt.Println("part1:", position(points, map[string]point{}, "SHOVEL"))
}

func position(points map[string][]string, visited map[string]point, pos string) point {
	if v, ok := visited[pos]; ok {
		return v
	}

	var p point

	for _, guide := range points[pos] {
		if m := reAt.FindStringSubmatch(guide); m != nil {
			p = point{util.ParseInt(m[1]), util.ParseInt(m[2])}
		} else if m := reFrom.FindStringSubmatch(guide); m != nil {
			otherPos := position(points, visited, m[3])
			p = point{otherPos.x + util.ParseInt(m[1]), otherPos.y + util.ParseInt(m[2])}
		} else if m := reBetween.FindStringSubmatch(guide); m != nil {
			a := position(points, visited, m[1])
			b := position(points, visited, m[2])
			p = point{(a.x + b.x) / 2, (a.y + b.y) / 2}
		} else {
			fmt.Println("No match")
		}
	}

	visited[pos] = p
	return p
}

type floatPoint struct {
	x, y float64
}

type edge struct {
	to     string
	offset floatPoint
}

type place struct {
	root   string
	offset floatPoint
}

type midpoint struct {
	mid, a, b string
}

func part2(path string) {
	input := util.ToStringSlice(path)

	graph := map[string][]edge{}
	midpoints := []midpoint{{"ROOT", "ROOT", "ROOT"}}

	for _, line := range input {
		s := strings.SplitN(line, " ", 2)
		if m := reAt.FindStringSubmatch(s[1]); m != nil {
			graph["ROOT"] = append(graph["ROOT"], edge{to: s[0], offset: floatPoint{x: float64(util.ParseInt(m[1])), y: float64(util.ParseInt(m[2]))}})
			graph[s[0]] = append(graph[s[0]], edge{to: "ROOT", offset: floatPoint{x: float64(-util.ParseInt(m[1])), y: float64(-util.ParseInt(m[2]))}})
		} else if m := reFrom.FindStringSubmatch(s[1]); m != nil {
			graph[m[3]] = append(graph[m[3]], edge{to: s[0], offset: floatPoint{x: float64(util.ParseInt(m[1])), y: float64(util.ParseInt(m[2]))}})
			graph[s[0]] = append(graph[s[0]], edge{to: m[3], offset: floatPoint{x: float64(-util.ParseInt(m[1])), y: float64(-util.ParseInt(m[2]))}})
		} else if m := reBetween.FindStringSubmatch(s[1]); m != nil {
			for _, name := range []string{s[0], m[1], m[2]} {
				if _, ok := graph[name]; !ok {
					graph[name] = nil
				}
			}
			midpoints = append(midpoints, midpoint{mid: s[0], a: m[1], b: m[2]})
		}
	}

	for {
		visited := map[string]place{}
		walk(graph, visited, "ROOT", "ROOT", floatPoint{})
		for key := range graph {
			walk(graph, visited, key, key, floatPoint{0, 0})
		}

		added := false

		for i, a := range midpoints {
			for _, original := range midpoints[i+1:] {
				for _, b := range [2]midpoint{original, {mid: original.mid, a: original.b, b: original.a}} {
					left, hasLeft := offsetBetween(visited, a.a, b.a)
					right, hasRight := offsetBetween(visited, a.b, b.b)
					mid, hasMid := offsetBetween(visited, a.mid, b.mid)

					var from, to string
					var d floatPoint

					switch {
					case hasLeft && hasRight && !hasMid:
						from, to = a.mid, b.mid
						d = floatPoint{x: (left.x + right.x) / 2, y: (left.y + right.y) / 2}
					case hasMid && hasRight && !hasLeft:
						from, to = a.a, b.a
						d = floatPoint{x: 2*mid.x - right.x, y: 2*mid.y - right.y}
					case hasMid && hasLeft && !hasRight:
						from, to = a.b, b.b
						d = floatPoint{x: 2*mid.x - left.x, y: 2*mid.y - left.y}
					default:
						continue
					}

					graph[from] = append(graph[from], edge{to: to, offset: d})
					graph[to] = append(graph[to], edge{to: from, offset: floatPoint{x: -d.x, y: -d.y}})

					added = true
				}
			}
		}

		if !added {
			break
		}
	}

	visited := map[string]place{}
	walk(graph, visited, "ROOT", "ROOT", floatPoint{})

	fmt.Printf("part1: %g,%g\n", visited["SHOVEL"].offset.x, visited["SHOVEL"].offset.y)
	fmt.Printf("part2: %g,%g\n", visited["X"].offset.x, visited["X"].offset.y)
}

func walk(graph map[string][]edge, visited map[string]place, root, to string, offset floatPoint) {
	if _, ok := visited[to]; ok {
		return
	}

	visited[to] = place{root: root, offset: offset}

	for _, e := range graph[to] {
		walk(graph, visited, root, e.to, floatPoint{
			x: offset.x + e.offset.x,
			y: offset.y + e.offset.y,
		})
	}
}

func offsetBetween(visited map[string]place, from, to string) (floatPoint, bool) {
	a, b := visited[from], visited[to]
	if a.root != b.root {
		return floatPoint{}, false
	}
	return floatPoint{x: b.offset.x - a.offset.x, y: b.offset.y - a.offset.y}, true

}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	// part1(util.InputPath(YEAR, DAY))
	// part2(util.ExamplePath(YEAR, DAY))
	part2(util.InputPath(YEAR, DAY))
}
