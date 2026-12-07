package main

import (
	_ "embed"
	"flag"
	"fmt"
	"image"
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

func part2(input string) string {
	graph := parseInput(input)
	grid := graphToGrid(graph)

	var targetId, targetX, targetY int
	var dest1, dest2, dest3, pos1, pos2, pos3, posTarget image.Point

	if strings.HasPrefix(input, "7-8") { // example
		targetId = 7
		dest1 = image.Pt(11, 20)
		dest2 = image.Pt(10, 22)
		dest3 = image.Pt(12, 20)
	} else {
		targetId = 2026
		dest1 = image.Pt(47, 30)
		dest2 = image.Pt(29, 59)
		dest3 = image.Pt(56, 35)
	}

	for j, row := range grid {
		for i, id := range row {
			switch id {
			case 1:
				pos1 = image.Pt(i, j)
			case 2:
				pos2 = image.Pt(i, j)
			case 3:
				pos3 = image.Pt(i, j)
			case targetId:
				posTarget = image.Pt(i, j)
			}
		}
	}

	// Problem takes the form of affine transformation matrix:
	//
	//   [destX]      [r1, r2, translateX]     [locX]
	//   [destY]  :=  [r3, r4, translateY]  *  [locY]
	//   [1    ]      [0,  0,  1,        ]     [1   ]
	//
	// with r1, r2, etc. describing both reflection & rotation, and having magnitude 0 or 1.
	// Furthermore, if r1 = 0, then r4 will = 0, because all rotations are 90 deg.
	// Similarly, if r2 = 0, then r3 will also = 0.
	//
	// We can "solve" (ie. guess & check) by running matrix multiplication with all possible r values.

	rCandidates := [][]int{
		{1, 0, 0, 1},
		{1, 0, 0, -1},
		{-1, 0, 0, 1},
		{-1, 0, 0, -1},
		{0, 1, 1, 0},
		{0, -1, 1, 0},
		{0, 1, -1, 0},
		{0, -1, -1, 0},
	}

	for _, c := range rCandidates {
		// assume r, calculate tx, ty
		r1, r2, r3, r4 := c[0], c[1], c[2], c[3]
		translateX := dest1.X - r1*pos1.X - r2*pos1.Y
		translateY := dest1.Y - r3*pos1.X - r4*pos1.Y

		// validate
		if r1*pos2.X+r2*pos2.Y+translateX == dest2.X &&
			r1*pos3.X+r2*pos3.Y+translateX == dest3.X &&
			r3*pos2.X+r4*pos2.Y+translateY == dest2.Y &&
			r3*pos3.X+r4*pos3.Y+translateY == dest3.Y {
			// found
			targetX = r1*posTarget.X + r2*posTarget.Y + translateX
			targetY = r3*posTarget.X + r4*posTarget.Y + translateY
			break
		}
	}

	return fmt.Sprintf("%d,%d", targetX, targetY)
}
