package adventofcode2026

import (
	"fmt"
	"strconv"
	"strings"
)

func D7p2(input string, target string) []int {
	found := make(map[string][]int)
	retryList := make(map[string][]func() bool)

	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.SplitN(line, " is ", 2)
		fieldName := parts[0]
		instruction := parts[1]

		if after, ok := strings.CutPrefix(instruction, "at "); ok {
			res := []int{}
			for numStr := range strings.SplitSeq(after, ",") {
				n, _ := strconv.Atoi(numStr)
				res = append(res, n)
			}
			found[fieldName] = res
			continue
		}

		if after, ok := strings.CutPrefix(instruction, "between "); ok {
			targets := strings.SplitN(after, " and ", 2)
			f := func() bool {
				a, okA := found[targets[0]]
				b, okB := found[targets[1]]
				if !okA || !okB {
					return false
				}

				res := make([]int, 2)
				res[0] = (a[0] + b[0]) / 2
				res[1] = (a[1] + b[1]) / 2

				found[fieldName] = res
				return true
			}
			retryList[fieldName] = append(retryList[fieldName], f)

			mkF := func(fieldN, doublerN, fromN string) func() bool {
				return func() bool {
					to, okTo := found[doublerN]
					from, okFrom := found[fromN]
					if !okTo || !okFrom {
						return false
					}

					res := make([]int, 2)
					res[0] = to[0] + (to[0] - from[0])
					res[1] = to[1] + (to[1] - from[1])

					found[fieldN] = res
					return true
				}
			}

			retryList[targets[0]] = append(
				retryList[targets[0]],
				mkF(targets[0], parts[0], targets[1]),
			)
			retryList[targets[1]] = append(
				retryList[targets[1]],
				mkF(targets[1], parts[0], targets[0]),
			)

			continue
		}

		if p := strings.SplitN(parts[1], " from ", 2); len(p) == 2 {
			mkF := func(fieldN, fromName string, mult int) func() bool {
				offset := make([]int, 2)
				for i, part := range strings.Split(p[0], ",") {
					offset[i], _ = strconv.Atoi(part)
					offset[i] *= mult
				}
				return func() bool {
					from, fromOk := found[fromName]
					if !fromOk {
						return false
					}
					res := make([]int, 2)
					res[0] = from[0] + offset[0]
					res[1] = from[1] + offset[1]

					found[fieldN] = res
					return true
				}
			}
			retryList[fieldName] = append(
				retryList[fieldName],
				mkF(fieldName, p[1], 1),
				mkF(p[1], fieldName, -1),
			)
			retryList[p[1]] = append(
				retryList[p[1]],
				mkF(p[1], fieldName, -1),
			)

			continue
		}

		panic("unknown " + line)
	}

	prevLoop := 0
	for len(found) > prevLoop {
		prevLoop = len(found)
	loopNext:
		for k, funcs := range retryList {
			for _, f := range funcs {
				if f() {
					fmt.Printf("%v/%v\n", len(found), len(found)+len(retryList))
					delete(retryList, k)
					if k == target {
						return found[k]
					}
					continue loopNext
				}
			}
		}
	}

	panic("build hard version")
}
