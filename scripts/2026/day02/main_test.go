package main

import (
	"testing"
)

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "obbvb",
			input: "obbvb",
			want:  16,
		},
		{
			name:  "roygbv",
			input: "roygbv",
			want:  11,
		},
		{
			name:  "vbgyor",
			input: "vbgyor",
			want:  30,
		},
		{
			name:  "vvvvvv",
			input: "vvvvvv",
			want:  35,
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
			name:  "rybryb",
			input: "rybryb",
			want:  32,
		},
		{
			name:  "vrvbvg",
			input: "vrvbvg",
			want:  33,
		},
		{
			name:  "groovyyoyo",
			input: "groovyyoyo",
			want:  55,
		},
		{
			name:  "roygbvroygbvroygbv",
			input: "roygbvroygbvroygbv",
			want:  103,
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
