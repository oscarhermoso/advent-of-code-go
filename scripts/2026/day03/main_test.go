package main

import (
	"testing"
)

var example string

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "example1",
			input: `#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			name: "example2",
			input: `.#..#
.....
.....
.#..#
.....`,
			want: 1,
		},
		{
			name: "example3",
			input: `.....
.....
.##..
.##..
.....`,
			want: 1,
		},
		{
			name: "example4",
			input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 1,
		},
		{
			name: "example5",
			input: `#..#
.##.
.##.
#..#`,
			want: 2,
		},
		{
			name: "example6",
			input: `#...#
.....
..#.#
.....
#.#.#`,
			want: 2,
		},
		{
			name: "example7",
			input: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			want: 2,
		},
		{
			name: "example8",
			input: `.##..
.##.#
.....
#.##.
..##.`,
			want: 2,
		},
		{
			name: "example9",
			input: `#.#.#
.....
#.#.#
.....
#.#.#`,
			want: 5,
		},
		{
			name: "example10",
			input: `#####
#####
#####
#####
#####`,
			want: 30,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "example1",
			input: `#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			name: "example2",
			input: `.#...
....#
.....
#....
...#.`,
			want: 1,
		},
		{
			name: "example3",
			input: `..#..
.....
#...#
.....
..#..`,
			want: 1,
		},
		{
			name: "example4",
			input: `....#..
.......
#......
.......
......#
.......
..#....`,
			want: 1,
		},
		{
			name: "example5",
			input: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			want: 6,
		},
		{
			name: "example6",
			input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			want: 6,
		},
		{
			name: "example7",
			input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 5,
		},
		{
			name: "example8",
			input: `#######
#######
#######
#######
#######
#######
#######`,
			want: 196,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
