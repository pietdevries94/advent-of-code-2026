package adventofcode2026

import (
	"math/big"
	"strconv"
	"strings"
)

func D5p1(input string) int {
	buttons := StringToButtons(input)
	seen := make(map[int]int)
	PressButtons(seen, buttons, 0, 0)

	total := 0
	for k, _ := range seen {
		total += k
	}
	return total
}

func D5p2(input string) int {
	buttons := StringToButtons(input)
	seen := make(map[int]bool)
	PressButtonsPart2(seen, buttons, 0)

	total := 0
	for k, _ := range seen {
		total += k
	}
	return total
}

func PressButtons(seen map[int]int, buttons []func(int) int, depth int, val int) {
	for _, b := range buttons {
		newVal := b(val)
		if newVal == val {
			continue
		}

		if at, ok := seen[newVal]; ok && at <= depth {
			continue
		}
		seen[newVal] = depth

		if depth == 2 {
			continue
		}

		PressButtons(seen, buttons, depth+1, newVal)
	}
}

func PressButtonsPart2(seen map[int]bool, buttons []func(int) int, val int) {
	for _, b := range buttons {
		newVal := b(val)
		if newVal == val {
			continue
		}
		if newVal > 9999 {
			continue
		}

		if _, ok := seen[newVal]; ok {
			continue
		}
		seen[newVal] = true

		PressButtonsPart2(seen, buttons, newVal)
	}
}

func StringToButtons(input string) []func(int) int {
	input = strings.TrimPrefix(input, "[")
	input = strings.TrimSuffix(input, "]")

	res := []func(int) int{}
	for str := range strings.SplitSeq(input, "] [") {
		res = append(res, ConvertButton(str))
	}

	return res
}

func ConvertButton(button string) func(startValue int) int {
	if button == "oct" {
		return func(startValue int) int {
			res, _ := strconv.Atoi(big.NewInt(int64(startValue)).Text(8))
			return res
		}
	}

	if button == "bksp" {
		return func(startValue int) int {
			return startValue / 10
		}
	}

	if parts := strings.Split(button, "->"); len(parts) == 2 {
		return func(startValue int) int {
			valStr := strconv.Itoa(startValue)
			valStr = strings.ReplaceAll(valStr, parts[0], parts[1])
			res, _ := strconv.Atoi(valStr)
			return res
		}
	}

	if prefix, ok := strings.CutPrefix(button, "*"); ok {
		amount, _ := strconv.Atoi(prefix)
		return func(startValue int) int {
			return startValue * amount
		}
	}

	if prefix, ok := strings.CutPrefix(button, "/"); ok {
		amount, _ := strconv.Atoi(prefix)
		return func(startValue int) int {
			return startValue / amount
		}
	}

	if i, err := strconv.Atoi(button); err == nil {
		return func(startValue int) int {
			return startValue*10 + i
		}
	}
	panic("unknown button type: " + button)
}
