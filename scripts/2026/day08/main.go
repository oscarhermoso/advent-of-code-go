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

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func parseInput(input string) (seed string, pwStart, pwLength int) {
	lines := strings.Split(input, "\n")
	seed, _ = strings.CutPrefix(lines[0], "Seed: ")
	pwStartStr, _ := strings.CutPrefix(lines[1], "Password start: ")
	pwStart, _ = strconv.Atoi(pwStartStr)
	pwLengthStr, _ := strings.CutPrefix(lines[2], "Password length: ")
	pwLength, _ = strconv.Atoi(pwLengthStr)
	return seed, pwStart, pwLength
}

func part1(input string) string {
	pw, pwStart, pwLength := parseInput(input)

	step := 1
	for len(pw) <= pwStart+pwLength {
		letters := pw[step-1 : step+step-1]
		reversed := reverseString(letters)
		pw += reversed
		step++
	}

	return pw[pwStart-1 : pwStart+pwLength-1]
}

func part2(input string) string {
	pw, pwStart, pwLength := parseInput(input)

	pwStart += 100000000000000

	// step := 1
	// for len(pw) <= pwStart+pwLength {
	// 	letters := pw[step-1 : step+step-1]
	// 	reversed := reverseString(letters)
	// 	pw += reversed
	// 	step++
	// }

	return pw[pwStart-1 : pwStart+pwLength-1]
}
