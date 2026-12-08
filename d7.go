package adventofcode2026

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
)

func D7(input string, target string) []int {
	raw := inputToRawMap(input)
	found := map[string][]int{}
	seen := map[string]bool{}
	return getD7Coords(raw, found, seen, target)
}

func getD7Coords(raw map[string][]string, found map[string][]int, seen map[string]bool, target string) []int {
	if val, ok := found[target]; ok {
		return val
	}
	if _, ok := seen[target]; ok {
		return nil
	}
	seen[target] = true
	l := raw[target]
	for _, str := range l {
		res := getD7CoordsForStr(raw, found, seen, str)
		if res != nil {
			fmt.Printf("%v/%v\n", len(found), len(raw))
			found[target] = res
			return res
		}
	}
	return nil
}

func getD7CoordsForStr(raw map[string][]string, found map[string][]int, seen map[string]bool, str string) []int {
	if after, ok := strings.CutPrefix(str, "at "); ok {
		res := []int{}
		for numStr := range strings.SplitSeq(after, ",") {
			n, _ := strconv.Atoi(numStr)
			res = append(res, n)
		}
		return res
	}

	if after, ok := strings.CutPrefix(str, "between "); ok {
		targets := strings.SplitN(after, " and ", 2)
		a := getD7Coords(raw, found, maps.Clone(seen), targets[0])
		b := getD7Coords(raw, found, maps.Clone(seen), targets[1])
		if a == nil || b == nil {
			return nil
		}

		res := make([]int, 2)
		res[0] = (a[0] + b[0]) / 2
		res[1] = (a[1] + b[1]) / 2

		return res
	}

	if after, ok := strings.CutPrefix(str, "double "); ok {
		targets := strings.SplitN(after, " from ", 2)
		to := getD7Coords(raw, found, maps.Clone(seen), targets[0])
		from := getD7Coords(raw, found, maps.Clone(seen), targets[1])
		if to == nil || from == nil {
			return nil
		}

		res := make([]int, 2)
		res[0] = to[0] + (to[0] - from[0])
		res[1] = to[1] + (to[1] - from[1])

		return res
	}

	parts := strings.SplitN(str, " from ", 2)
	offset := make([]int, 2)
	for i, part := range strings.Split(parts[0], ",") {
		offset[i], _ = strconv.Atoi(part)
	}
	from := getD7Coords(raw, found, maps.Clone(seen), parts[1])
	if from == nil {
		return nil
	}
	res := make([]int, 2)
	res[0] = from[0] + offset[0]
	res[1] = from[1] + offset[1]

	return res
}

func inputToRawMap(input string) map[string][]string {
	m := make(map[string][]string)
	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.SplitN(line, " is ", 2)
		m[parts[0]] = append(m[parts[0]], parts[1])

		if p := strings.SplitN(parts[1], " from ", 2); len(p) == 2 {
			offset := make([]int, 2)
			for i, part := range strings.Split(p[0], ",") {
				offset[i], _ = strconv.Atoi(part)
				offset[i] = -offset[i]
			}
			m[p[1]] = append(m[p[1]], fmt.Sprintf("%v,%v from %v", offset[0], offset[1], parts[0]))
		}

		if after, ok := strings.CutPrefix(parts[1], "between "); ok {
			targets := strings.SplitN(after, " and ", 2)
			m[targets[0]] = append(m[targets[0]], fmt.Sprintf("double %v from %v", parts[0], targets[1]))
			m[targets[1]] = append(m[targets[1]], fmt.Sprintf("double %v from %v", parts[0], targets[0]))
		}
	}

	return m
}
