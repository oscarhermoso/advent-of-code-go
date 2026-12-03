package main

import (
	_ "embed"
	"flag"
	"fmt"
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

func part1(input string) int {
	dist := 0

	for _, char := range input {
		current := dist % 6
		dest := strings.Index("roygbv", string(char))
		if dest > current {
			dist += dest - current
		} else {
			dist += 6 + dest - current
		}
	}

	return dist
}

func part2(input string) int {
	dist := 0
	counts := make(map[rune]int)

	for _, char := range input {
		count := counts[char]
		count += 1
		counts[char] = count
	}

	r := counts['r']
	o := counts['o']
	y := counts['y']
	g := counts['g']
	b := counts['b']
	v := counts['v']

	if r > 0 {
		dist += 6*r + 5 - dist%6
	}
	if v > 0 {
		dist += 6*v + 4 - dist%6
	}
	if b > 0 {
		dist += 6*b + 3 - dist%6
	}
	if g > 0 {
		dist += 6*g + 2 - dist%6
	}
	if y > 0 {
		dist += 6*y + 1 - dist%6
	}
	if o > 0 {
		dist += 6*o - dist%6
	}

	return dist - 5 // ?
}
