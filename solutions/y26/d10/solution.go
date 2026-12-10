package main

import (
	"container/heap"
	"fmt"
	"math"
	"strings"
	"sync"

	util "github.com/aKjeller/advent-of-code/utilities/go"
	"github.com/aKjeller/advent-of-code/utilities/go/ds"
)

const YEAR = "26"
const DAY = "10"

type direction [2]int

var (
	NORTH direction = [2]int{-1, 0}
	SOUTH direction = [2]int{1, 0}
	WEST  direction = [2]int{0, -1}
	EAST  direction = [2]int{0, 1}
)

var directions = [4]direction{NORTH, SOUTH, WEST, EAST}

type vertex struct {
	x int
	y int
}

type edge struct {
	start vertex
	end   vertex
	cost  int
}

type grid [][]rune

type region struct {
	graph    map[vertex][]edge
	robots   []vertex
	shelters []vertex
}

func getGrids(path string) []grid {
	input := util.ToString(path)

	areas := strings.Split(input, "\n\n")

	var grids []grid
	for _, area := range areas {
		var grid grid
		for _, r := range strings.Split(area, "\n") {
			var row []rune
			for _, v := range r {
				row = append(row, v)
			}
			grid = append(grid, row)
		}
		grids = append(grids, grid)
	}

	return grids
}

// ------ part 1 ------

func part1(path string) {
	grids := getGrids(path)

	var regions []region
	for _, grid := range grids {
		var robots []vertex
		var shelters []vertex
		graph := map[vertex][]edge{}
		for i := range grid {
			for j := range grid[i] {
				if grid[i][j] == '#' {
					continue
				}
				v := vertex{i, j}
				if grid[v.x][v.y] == '@' {
					robots = append(robots, v)
				}
				if grid[v.x][v.y] == 'S' {
					shelters = append(shelters, v)
				}
				for _, dir := range directions {
					if grid[v.x+dir[0]][v.y+dir[1]] != '#' {
						graph[v] = append(graph[v], edge{v, vertex{v.x + dir[0], v.y + dir[1]}, 1})
					}
				}
			}
		}
		regions = append(regions, region{graph, robots, shelters})
	}

	score := 1
	for _, region := range regions {
		costs := make([][]int, len(region.robots))
		for r, robot := range region.robots {
			dists := make([]int, len(region.shelters))
			for s, shelter := range region.shelters {
				dists[s] = dijkstra(region.graph, robot, shelter)
			}
			costs[r] = dists
		}
		score *= lowestSum(costs)
	}

	fmt.Println("part1: ", score)
}

// LOL, each robot can only find one shelter :(
func lowestSum(arrays [][]int) int {
	used := make([]bool, len(arrays[0]))
	best := math.MaxInt

	var search func(arrayIndex, sum int)
	search = func(arrayIndex, sum int) {
		if arrayIndex == len(arrays) {
			if sum < best {
				best = sum
			}
			return
		}

		for i, v := range arrays[arrayIndex] {
			if v <= 0 || used[i] {
				continue
			}

			used[i] = true
			search(arrayIndex+1, sum+v)
			used[i] = false
		}
	}

	search(0, 0)
	return best
}

func dijkstra(graph map[vertex][]edge, start, end vertex) int {
	dist := make(map[vertex]int)
	for v := range graph {
		dist[v] = math.MaxInt
	}
	dist[start] = 0

	unvisited := &ds.PriorityQueue[vertex]{}
	heap.Init(unvisited)
	heap.Push(unvisited, ds.Item[vertex]{Value: start, Priority: 0})

	visited := make(map[vertex]bool)

	for unvisited.Len() > 0 {
		current := heap.Pop(unvisited).(ds.Item[vertex]).Value

		if current.x == end.x && current.y == end.y {
			return dist[current]
		}

		if visited[current] {
			continue
		}

		visited[current] = true
		for _, e := range graph[current] {
			if visited[e.end] {
				continue
			}
			newDist := dist[current] + e.cost
			if newDist < dist[e.end] {
				dist[e.end] = newDist
				heap.Push(unvisited, ds.Item[vertex]{Value: e.end, Priority: newDist})
			}
		}
	}
	return -1
}

// ------ part 2 ------

func part2(path string) {
	grids := getGrids(path)

	wg := sync.WaitGroup{}
	scores := make([]int, len(grids))

	for i, grid := range grids {
		wg.Go(func() {
			var robots []vertex
			var shelters []vertex
			for i := range grid {
				for j := range grid[i] {
					v := vertex{i, j}
					if grid[v.x][v.y] == '@' {
						robots = append(robots, v)
					}
					if grid[v.x][v.y] == 'S' {
						shelters = append(shelters, v)
					}
				}
			}
			scores[i] = multiDijkstra(grid, robots, shelters)
		})
	}

	wg.Wait()

	score := 1
	for _, s := range scores {
		score *= s
	}

	fmt.Println("part2: ", score)
}

func multiDijkstra(grid grid, start []vertex, end []vertex) int {
	dist := make(map[string]int)
	dist[hash(start)] = 0

	unvisited := &ds.PriorityQueue[[]vertex]{}
	heap.Init(unvisited)
	heap.Push(unvisited, ds.Item[[]vertex]{Value: start, Priority: 0})

	visited := make(map[string]bool)

	for unvisited.Len() > 0 {
		current := heap.Pop(unvisited).(ds.Item[[]vertex]).Value

		valid := true
		for i, c := range current {
			if c.x != end[i].x || c.y != end[i].y {
				valid = false
				break
			}
		}
		if valid {
			return distance(dist, current)
		}

		if visited[hash(current)] {
			continue
		}

		visited[hash(current)] = true
		for _, dir := range directions {
			var edge []vertex
			for _, v := range current {
				edge = append(edge, getEdgeForDir(grid, v, dir))
			}
			if visited[hash(edge)] {
				continue
			}
			newDist := distance(dist, current) + 1
			if newDist < distance(dist, edge) {
				dist[hash(edge)] = newDist
				heap.Push(unvisited, ds.Item[[]vertex]{Value: edge, Priority: newDist + maxManhattan(grid, edge, end)})
			}

		}
	}
	return -1
}

func hash(v []vertex) string {
	return byteHashUint8(v)
}

func maxManhattan(g grid, start []vertex, end []vertex) int {
	dist := 0
	for i := range start {
		dist = max(dist, util.Abs(start[i].x-end[i].x)+util.Abs(start[i].y-end[i].y))
	}
	return dist
}

func distance(dist map[string]int, key []vertex) int {
	if v, ok := dist[hash(key)]; ok {
		return v
	}
	return math.MaxInt
}

func getEdgeForDir(grid grid, v vertex, dir direction) vertex {
	if grid[v.x+dir[0]][v.y] != '#' {
		v.x = v.x + dir[0]
	}
	if grid[v.x][v.y+dir[1]] != '#' {
		v.y = v.y + dir[1]
	}
	return v
}

func main() {
	// part1(util.ExamplePath(YEAR, DAY))
	// part1(util.InputPath(YEAR, DAY))
	// part2(util.ExamplePath(YEAR, DAY))
	part2(util.InputPath(YEAR, DAY))
}
