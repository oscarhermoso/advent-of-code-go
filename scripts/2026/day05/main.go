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

func parseInput(input string) (operations []func(int) int) {
	for _, str := range strings.Split(input, " ") {
		if len(str) == 3 {
			n, _ := strconv.Atoi(str[1:2])
			operations = append(operations, func(i int) int {
				if i == 0 {
					return n
				}
				return i*10 + n
			})
		} else if str[1] == '*' {
			n, _ := strconv.Atoi(str[2:3])
			operations = append(operations, func(i int) int {
				return i * n
			})
		} else if str[1] == '/' {
			n, _ := strconv.Atoi(str[2:3])
			operations = append(operations, func(i int) int {
				return i / n // golang rounds towards zero, not a problem because values are positive
			})
		} else if str[2:4] == "->" {
			r := strings.NewReplacer(str[1:2], str[4:5])
			operations = append(operations, func(i int) int {
				str := strconv.Itoa(i)
				replaced := r.Replace(str)
				asInt, _ := strconv.Atoi(replaced)
				return asInt
			})
		} else if str == "[oct]" {
			operations = append(operations, func(i int) int {
				octalForm := fmt.Sprintf("%o", i)
				asInt, _ := strconv.Atoi(octalForm)
				return asInt
			})
		} else if str == "[bksp]" {
			operations = append(operations, func(i int) int {
				return i / 10
			})
		} else {
			panic(fmt.Errorf("unhandled operation %s", str))
		}
	}
	return operations
}

func part1(input string) (ans int) {
	operations := parseInput(input)

	seen := make(map[int]bool)
	seen[0] = true

	for _, op1 := range operations {
		for _, op2 := range operations {
			for _, op3 := range operations {
				n := op1(op2(op3(0)))
				seen[n] = true
			}
		}
	}

	for n := range seen {
		ans += n
	}

	return ans
}

func part2(input string) (ans int) {
	operations := parseInput(input)

	seen := make(map[int]bool)
	seen[0] = true

	queue := []int{0}

	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		for _, op := range operations {
			n := op(i)
			if n > 9999 || seen[n] {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
			ans += n
		}
	}

	return ans
}
