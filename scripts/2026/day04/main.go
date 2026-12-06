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

func part1(input string) (ans int) {
	for _, line := range strings.Split(input, "\n") {
		found := false
		i := 1
		for !found {
			pattern := []rune(line[:i])

			for j, char := range line {
				if char == '?' || char == pattern[j%len(pattern)] {
					// okay
				} else if pattern[j%len(pattern)] == '?' {
					pattern[j%len(pattern)] = char
				} else {
					i += 1
					break
				}
				if j == len(line)-1 {
					found = true
					ans += len(pattern)
				}
			}

		}
	}

	return ans
}

func part2(input string) (ans int) {
	splitInput := strings.Split(input, "\n")
	line := strings.Join(splitInput, "")

	found := false
	i := 1
	for !found {
		pattern := []rune(line[:i])

		for j, char := range line {
			if char == '?' || char == pattern[j%len(pattern)] {
				// okay
			} else if pattern[j%len(pattern)] == '?' {
				pattern[j%len(pattern)] = char
			} else {
				i += 1
				break
			}
			if j == len(line)-1 {
				found = true
				ans += len(pattern)
			}
		}

	}

	return ans
}
