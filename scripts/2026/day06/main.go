package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
}

func main() {
	var part int
	flag.IntVar(&part, "part", 1, "part 1 or 2")
	flag.Parse()
	fmt.Println("Running part", part)

	if part == 1 {
		ans := part1(input)
		fmt.Println("Output:", ans)
	} else {
		ans := part2(input)
		fmt.Println("Output:", ans)
	}
}

func parseInput(input string) (ans map[int][]int) {
	graph := make(map[int][]int)

	for _, line := range strings.Split(input, "\n") {
		str1, rest, _ := strings.Cut(line, "-")
		id1, _ := strconv.Atoi(str1)
		if _, exists := graph[id1]; !exists {
			graph[id1] = []int{}
		}
		for _, str2 := range strings.Split(rest, ",") {
			id2, _ := strconv.Atoi(str2)
			graph[id1] = append(graph[id1], id2)
			graph[id2] = append(graph[id2], id1)
		}
	}
	return graph
}

func graphToGrid(graph map[int][]int) [][]int {
	var corner int
	var cornerAdj []int
	for id, edges := range graph {
		if len(edges) == 2 {
			corner = id
			cornerAdj = edges
			break
		}
	}

	grid := [][]int{
		{corner, cornerAdj[0]},
		{cornerAdj[1]},
	}

	// top edge
	for {
		prev := grid[0][len(grid[0])-2]
		curr := grid[0][len(grid[0])-1]
		if len(graph[curr]) == 2 {
			break
		}
		for _, next := range graph[curr] {
			if next == prev || len(graph[next]) == 4 {
				continue
			}
			grid[0] = append(grid[0], next)
			break
		}
	}

	// left edge
	for {
		prev := grid[len(grid)-2][0]
		curr := grid[len(grid)-1][0]
		if len(graph[curr]) == 2 {
			break
		}
		for _, next := range graph[curr] {
			if next == prev || len(graph[next]) == 4 {
				continue
			}
			grid = append(grid, []int{next})
			break
		}
	}

	// fill rest
	for i := 1; i < len(grid[0]); i += 1 {
		for j := 1; j < len(grid); j += 1 {
			above := grid[j-1][i]
			left := grid[j][i-1]
			diag := grid[j-1][i-1]

		findAdj:
			for _, n1 := range graph[above] {
				for _, n2 := range graph[left] {
					if n1 == n2 && n1 != diag {
						grid[j] = append(grid[j], n1)
						break findAdj
					}
				}
			}
		}
	}

	return grid
}

func part1(input string) int {
	graph := parseInput(input)
	grid := graphToGrid(graph)

	w := len(grid[0])
	h := len(grid)

	return grid[h/2][w/2]
}

func part2(input string) int {
	graph := parseInput(input)
	grid := graphToGrid(graph)
	_ = grid

	return 0
}
