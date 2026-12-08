package main

import (
	"aoc2026/helpers"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Part 1: " + strconv.Itoa(solve1(parse())))
	fmt.Println("Part 2: " + strconv.Itoa(solve2(parse())))
}

func solve1(in []string) int {
	m := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}
	distance := 0
	var start, end int
	i := 0
	for i < len(in) {
		end = m[in[i]]
		distance += (end-start+5)%6 + 1
		start = end
		i++
	}
	return distance
}

func solve2(in []string) int {
	return len(in)*6 - 5
}

func parse() []string {
	in := helpers.TxtToList(2, false)
	fmt.Println(in)
	out := strings.Split(in[0], "")

	return out
}
