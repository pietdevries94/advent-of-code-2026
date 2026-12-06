package adventofcode2026

import (
	"strconv"
	"strings"
)

func D6p1(input string) int {
	m := inputToMap(input)
	grid, _ := mapToGrid(m)

	middle := len(grid) / 2
	return grid[middle][middle]
}

func D6p2(input string, orientation map[int][]int, target int) []int {
	m := inputToMap(input)
	_, seen := mapToGrid(m)

	targetCoords := seen[target]

	orientationOffset := getOffsets(orientation)
	seenOffset := getOffsets(seen)

	if (abs(orientationOffset[0]) > abs(orientationOffset[1])) != (abs(seenOffset[0]) > abs(seenOffset[1])) {
		seen[1] = rotate(seen[1])
		seen[2] = rotate(seen[2])
		targetCoords = rotate(targetCoords)
		seenOffset = getOffsets(seen)
	}

	if orientationOffset[0] != seenOffset[0] {
		seen[1][0] = -seen[1][0]
		seen[2][0] = -seen[2][0]
		targetCoords[0] = -targetCoords[0]
	}

	if orientationOffset[1] != seenOffset[1] {
		seen[1][1] = -seen[1][1]
		seen[2][1] = -seen[2][1]
		targetCoords[1] = -targetCoords[1]
	}

	targetCoords[0] = targetCoords[0] + orientation[1][0] - seen[1][0]
	targetCoords[1] = targetCoords[1] + orientation[1][1] - seen[1][1]

	return targetCoords
}

func rotate(in []int) []int {
	return []int{in[1], -in[0]}
}

func getOffsets(m map[int][]int) []int {
	return []int{
		m[2][0] - m[1][0],
		m[2][1] - m[1][1],
	}
}

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

func mapToGrid(m map[int][]int) ([][]int, map[int][]int) {
	line := []int{}
	placed := map[int][]int{}

	// First find a corner
	prev := 0
	for k, v := range m {
		if len(v) != 2 {
			continue
		}

		line = []int{k}
		prev = k
		placed[k] = []int{0, 0}
		break
	}

	// Pick the next randomly
	prev = m[prev][0]
	line = append(line, prev)
	placed[prev] = []int{0, 1}

	// now we build the first line
	y := 2
	for len(m[prev]) > 2 {
		for _, k := range m[prev] {
			if _, ok := placed[k]; ok {
				continue
			}
			if len(m[k]) > 3 {
				continue
			}
			line = append(line, k)
			placed[k] = []int{0, y}
			prev = k
			y++
		}
	}

	size := len(line)
	res := make([][]int, size)
	res[0] = line

	for x := 1; x < size; x++ {
		res[x] = make([]int, size)
		for _, k := range m[res[x-1][0]] {
			_, ok := placed[k]
			if !ok {
				res[x][0] = k
				placed[k] = []int{x, 0}
				break
			}
		}

		for y := range size {
			for _, k1 := range m[res[x-1][y]] {
				if _, ok := placed[k1]; ok {
					continue
				}
				res[x][y] = k1
				placed[k1] = []int{x, y}
			}
		}
	}

	return res, placed
}

func inputToMap(input string) map[int][]int {
	m := make(map[int][]int)

	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.SplitN(line, "-", 2)
		n1, _ := strconv.Atoi(parts[0])
		for nStr := range strings.SplitSeq(parts[1], ",") {
			n2, _ := strconv.Atoi(nStr)

			s1, _ := m[n1]
			m[n1] = append(s1, n2)

			s2, _ := m[n2]
			m[n2] = append(s2, n1)
		}
	}

	return m
}
