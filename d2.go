package adventofcode2026

import "sort"

func D2p1(input string) int {
	sum := 0
	pos := 6
	for _, r := range input {
		target := runeToNumber(r)
		if pos >= target {
			pos -= 6
		}
		sum += target - pos
		pos = target
	}

	return sum
}

func D2p2(input string) int {
	sorted := make([]int, len(input))
	for i, r := range input {
		sorted[i] = runeToNumber(r)
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i] > sorted[j]
	})

	sum := 0
	pos := 6
	for _, target := range sorted {
		if pos >= target {
			pos -= 6
		}
		sum += target - pos
		pos = target
	}

	return sum
}

func runeToNumber(r rune) int {
	switch r {
	case 'r':
		return 6
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic("unknown rune: " + string(r))
	}
}
