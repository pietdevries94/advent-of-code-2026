package adventofcode2026

import (
	"sort"
	"strconv"
	"strings"
)

func D1p1(input string) int {
	counts := map[string]int{}
	for str := range strings.SplitSeq(input, "\n") {
		if str == "" {
			continue
		}
		prev, _ := counts[str]
		counts[str] = prev + 1
	}

	keys := []string{}
	for k := range counts {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	a, _ := strconv.Atoi(keys[0])
	b, _ := strconv.Atoi(keys[1])
	c, _ := strconv.Atoi(keys[2])

	return a * b * c
}

func D1p2(input string) int {
	counts := map[string]int{}
	for str := range strings.SplitSeq(input, "\n") {
		if str == "" {
			continue
		}
		prev, _ := counts[str]
		counts[str] = prev + 1
	}

	keys := []string{}
	for k := range counts {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] < counts[keys[j]]
	})

	a, _ := strconv.Atoi(keys[0])
	b, _ := strconv.Atoi(keys[1])
	c, _ := strconv.Atoi(keys[2])

	return a * b * c
}
