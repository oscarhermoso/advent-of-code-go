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

type Instruction struct {
	id         string
	location   *image.Point
	offsetFrom *struct {
		instruction *Instruction
		offset      image.Point
	}
	between    *[2]*Instruction
	reflection *struct {
		pivot  *Instruction
		target *Instruction
	}
}

func parseInput(input string) map[string]*Instruction {
	lines := strings.Split(input, "\n")
	instructions := make(map[string]*Instruction)

	for _, line := range lines {
		id, rest, _ := strings.Cut(line, " is ")

		if coords, found := strings.CutPrefix(rest, "at "); found {
			x, y, _ := strings.Cut(coords, ",")
			xInt, _ := strconv.Atoi(x)
			yInt, _ := strconv.Atoi(y)
			instructions[id] = &Instruction{id: id, location: &image.Point{xInt, yInt}}
		} else {
			instructions[id] = &Instruction{id: id}
		}
	}

	for _, line := range lines {
		id, rest, _ := strings.Cut(line, " is ")
		instruction := instructions[id]

		if between, found := strings.CutPrefix(rest, "between "); found {
			var other1, other2 *Instruction
			var exists bool
			otherId1, otherId2, _ := strings.Cut(between, " and ")
			if other1, exists = instructions[otherId1]; !exists {
				other1 = &Instruction{id: id}
				instructions[otherId1] = other1
			}
			if other2, exists = instructions[otherId2]; !exists {
				other2 = &Instruction{id: id}
				instructions[otherId1] = other2
			}
			instruction.between = &[2]*Instruction{
				other1,
				instructions[otherId2],
			}
			other1.reflection = &struct {
				pivot  *Instruction
				target *Instruction
			}{
				instruction, other2,
			}
			other2.reflection = &struct {
				pivot  *Instruction
				target *Instruction
			}{
				instruction, other1,
			}
		} else if offsetStr, otherId, found := strings.Cut(rest, " from "); found {
			x, y, _ := strings.Cut(offsetStr, ",")
			xInt, _ := strconv.Atoi(x)
			yInt, _ := strconv.Atoi(y)
			instruction.offsetFrom = &struct {
				instruction *Instruction
				offset      image.Point
			}{
				instructions[otherId],
				image.Pt(xInt, yInt),
			}
		}
	}

	return instructions
}

func part1(input string) string {
	instructions := parseInput(input)

	var dfs func(n *Instruction) image.Point
	dfs = func(n *Instruction) image.Point {
		if n.location != nil {
			return *n.location
		}
		if n.offsetFrom != nil {
			otherLoc := dfs(n.offsetFrom.instruction)
			return n.offsetFrom.offset.Add(otherLoc)
		}
		if n.between != nil {
			otherLoc1 := dfs(n.between[0])
			otherLoc2 := dfs(n.between[1])
			return otherLoc1.Add(otherLoc2).Div(2)
		}
		panic(fmt.Sprintf("unreachable, %s had nil values for all fields\n", n.id))
	}

	shovelLocation := dfs(instructions["SHOVEL"])

	return fmt.Sprintf("%d,%d", shovelLocation.X, shovelLocation.Y)
}

func part2(input string) string {
	instructions := parseInput(input)

	var dfs func(n *Instruction) image.Point
	dfs = func(n *Instruction) image.Point {
		if n.location != nil {
			return *n.location
		}
		if n.offsetFrom != nil {
			otherLoc := dfs(n.offsetFrom.instruction)
			return n.offsetFrom.offset.Add(otherLoc)
		}
		if n.between != nil {
			otherLoc1 := dfs(n.between[0])
			otherLoc2 := dfs(n.between[1])
			return otherLoc1.Add(otherLoc2).Div(2)
		}
		if n.reflection != nil {
			pivot := dfs(n.reflection.pivot)
			target := dfs(n.reflection.target)
			return pivot.Mul(2).Sub(target)
		}

		panic(fmt.Sprintf("unreachable, %s had nil values for all fields\n", n.id))
	}

	xLocation := dfs(instructions["X"])

	return fmt.Sprintf("%d,%d", xLocation.X, xLocation.Y)
}
