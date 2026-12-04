package adventofcode2026

import (
	"strings"
)

func D4p1(input string) int {
	sum := 0
	for str := range strings.SplitSeq(input, "\n") {
		sum += processD4Barcode(str)
	}
	return sum
}

func D4p2(input string) int {
	str := strings.ReplaceAll(input, "\n", "")
	return processD4Barcode(str)
}

func processD4Barcode(input string) int {
	for n := 1; n <= len(input); n++ {
		if check(input[:n], input) {
			return n
		}
	}
	return -1
}

func check(snippet, full string) bool {
	for i := range len(snippet) {
		snip := string(snippet[i])
		for j := i; j < len(full); j += len(snippet) {
			fullSnip := string(full[j])
			if snip == "?" {
				if fullSnip != "?" {
					snip = fullSnip
				}
				continue
			}
			if fullSnip != "?" && fullSnip != snip {
				return false
			}
		}
	}
	return true
}
