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
	// do this in init (not main) so test file has same input
	input = strings.TrimRight(input, "\n")
	if len(input) == 0 {
		panic("empty input.txt file")
	}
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
	parsed := parseInput(input)
	counts := make(map[int]int)

	for _, i := range parsed {
		count := counts[i]
		count += 1
		counts[i] = count
	}

	var max1, max2, max3, res1, res2, res3 int

	for i, count := range counts {
		if count > max1 && max1 <= max2 && max1 <= max3 {
			res1 = i
			max1 = count
		} else if count > max2 && max2 <= max1 && max2 <= max3 {
			res2 = i
			max2 = count
		} else if count > max3 && max3 <= max1 && max3 <= max2 {
			res3 = i
			max3 = count
		}
	}

	return res1 * res2 * res3
}

func part2(input string) int {
	parsed := parseInput(input)
	counts := make(map[int]int)

	for _, i := range parsed {
		count := counts[i]
		count += 1
		counts[i] = count
	}

	var max1, max2, max3, res1, res2, res3 int

	for i, count := range counts {
		if max1 == 0 || (count < max1 && max1 >= max2 && max1 >= max3) {
			res1 = i
			max1 = count
		} else if max2 == 0 || (count < max2 && max2 >= max1 && max2 >= max3) {
			res2 = i
			max2 = count
		} else if max3 == 0 || (count < max3 && max3 >= max1 && max3 >= max2) {
			res3 = i
			max3 = count
		}
	}

	return res1 * res2 * res3
}

func parseInput(input string) (ans []int) {
	for _, line := range strings.Split(input, "\n") {
		i, _ := strconv.Atoi(line)
		ans = append(ans, i)
	}
	return ans
}
