package main

import (
	"aoc2026/helpers"
	"fmt"
	"slices"
	"strconv"
)

func main() {
	fmt.Println("Part 1: " + strconv.Itoa(solve1(parse())))
	fmt.Println("Part 2: " + strconv.Itoa(solve2(parse())))
}

type obj struct {
	id    int
	count int
}

func solve1(in []int) int {
	m := make(map[int]int)
	top3 := []obj{}
	for i := range in {
		el := in[i]
		m[el] += 1

		existsIdx := slices.IndexFunc(top3, func(o obj) bool {
			return o.id == el
		})

		if existsIdx > -1 {
			top3[existsIdx].count = m[el]
		} else if len(top3) < 3 {
			top3 = append(top3, obj{id: el, count: m[el]})
		} else {
			minIdx := 0
			for j := range top3 {
				if top3[j].count < top3[minIdx].count {
					minIdx = j
				}
			}

			if top3[minIdx].count < m[el] {
				top3[minIdx].id = el
				top3[minIdx].count = m[el]
			}
		}
	}

	product := 1
	for i := range top3 {
		product = top3[i].id * product
	}
	return product
}

func solve2(in []int) int {
	m := make(map[int]int)
	min3 := []obj{}
	for i := range in {
		el := in[i]
		m[el] += 1
	}

	for key, value := range m {
		if len(min3) < 3 {
			min3 = append(min3, obj{id: key, count: value})
		} else {
			maxIdx := 0
			for j := range min3 {
				if min3[j].count > min3[maxIdx].count {
					maxIdx = j
				}
			}
			if min3[maxIdx].count > value {
				min3[maxIdx].id = key
				min3[maxIdx].count = value
			}
		}

	}

	product := 1
	for i := range min3 {
		product = min3[i].id * product
	}
	return product
}

func parse() []int {
	in := helpers.TxtToList(1, false)
	var out = []int{}

	for _, i := range in {
		toi, _ := strconv.Atoi(i)
		out = append(out, toi)
	}

	return out
}
