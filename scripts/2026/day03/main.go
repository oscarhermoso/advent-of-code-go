package main

import (
	_ "embed"
	"flag"
	"fmt"
	"image"
	"slices"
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

func parseInput(input string) (ans map[image.Point]bool) {
	lines := strings.Split(input, "\n")
	ans = make(map[image.Point]bool)
	for j, line := range lines {
		for i, char := range line {
			if char == '#' {
				ans[image.Pt(i, j)] = true
			}
		}
	}

	return ans
}

func part1(input string) int {
	pts := parseInput(input)

	squares := make(map[image.Rectangle]bool)

	for p1 := range pts {
		for p2 := range pts {
			if p1.X < p2.X && p1.Y < p2.Y && p2.X-p1.X == p2.Y-p1.Y && pts[image.Pt(p1.X, p2.Y)] && pts[image.Pt(p2.X, p1.Y)] {
				squares[image.Rect(p1.X, p1.Y, p2.X, p2.Y)] = true
			}
		}
	}

	return len(squares)
}

type RotatedRectangle [4]image.Point

func NewRotatedRectangle(a, b, c, d image.Point) RotatedRectangle {
	pts := [4]image.Point{a, b, c, d}
	slices.SortFunc(pts[:], func(p1, p2 image.Point) int {
		if p1.X != p2.X {
			return p1.X - p2.X
		}
		return p1.Y - p2.Y
	})
	return pts
}

func part2(input string) int {
	pts := parseInput(input)

	squares := make(map[RotatedRectangle]bool)
	count := 0

	for p1 := range pts {
		for p2 := range pts {
			if p1.X <= p2.X && p1.Y <= p2.Y && !p1.Eq(p2) {
				dx := p2.X - p1.X
				dy := p2.Y - p1.Y
				p3 := image.Pt(p1.X-dy, p1.Y+dx)
				if !pts[p3] {
					continue
				}
				p4 := image.Pt(p3.X+dx, p3.Y+dy)
				if !pts[p4] {
					continue
				}
				count += 1
				squares[NewRotatedRectangle(p1, p2, p3, p4)] = true
			}
		}
	}

	return len(squares)
}
