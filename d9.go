package adventofcode2026

import (
	"fmt"
	"slices"
	"strings"
)

func D9p1(input string) int {
	m := stringToMatrix(input)
	// printMatrix(m)

	m = fillMatrix(m)
	// printMatrix(m)

	return calculateMatrix(m)
}

func D9p2(input string) int {
	m := stringToMatrix(input)

	m[0][0] = 'F'
	m, _ = fillPath(m, 1, 0, 'w')

	return calculateMatrix(m)
}

func fillPath(m [][]rune, x, y int, origin rune) ([][]rune, bool) {
	options := getOptions(m, x, y)
	for _, option := range options {
		newM := setToCopy(m, x, y, option)
		if !validateGrid(newM) {
			continue
		}
		if x == 0 && y == 0 {
			if allFilled(newM) {
				return newM, true
			}
			return nil, false
		}
		newX, newY, newOrigin := move(x, y, origin, option)
		newM, ok := fillPath(newM, newX, newY, newOrigin)
		if ok {
			return newM, ok
		}
	}

	return nil, false
}

func allFilled(m [][]rune) bool {
	for _, line := range m {
		if slices.Contains(line, '.') {
			return false
		}
	}
	return true
}

func move(x, y int, origin rune, val rune) (int, int, rune) {
	switch origin {
	case 'n':
		switch val {
		case 'J':
			return x - 1, y, 'e'
		case '|':
			return x, y + 1, 'n'
		case 'L':
			return x + 1, y, 'w'
		}
	case 'e':
		switch val {
		case 'L':
			return x, y - 1, 's'
		case '-':
			return x - 1, y, 'e'
		case 'F':
			return x, y + 1, 'n'
		}
	case 's':
		switch val {
		case '7':
			return x - 1, y, 'e'
		case '|':
			return x, y - 1, 's'
		case 'F':
			return x + 1, y, 'w'
		}
	case 'w':
		switch val {
		case 'J':
			return x, y - 1, 's'
		case '-':
			return x + 1, y, 'w'
		case '7':
			return x, y + 1, 'n'
		}
	}

	panic("unknown combo: " + string(origin) + " " + string(val))
}

func setToCopy(m [][]rune, x, y int, val rune) [][]rune {
	res := slices.Clone(m)
	for y, line := range res {
		res[y] = slices.Clone(line)
	}
	res[y][x] = val
	return res
}

func validateGrid(m [][]rune) bool {
	for y, line := range m {
		for x, char := range line {
			if char != '.' {
				continue
			}

			if len(getOptions(m, x, y)) == 0 {
				return false
			}
		}
	}
	return true
}

func getOptions(m [][]rune, x, y int) []rune {
	cur := getSafe(m, x, y)
	if cur != '.' {
		return []rune{cur}
	}

	n := getSafe(m, x, y-1)
	e := getSafe(m, x+1, y)
	s := getSafe(m, x, y+1)
	w := getSafe(m, x-1, y)

	options := map[rune]bool{}
	must := map[rune]bool{}
	if n == '.' || n == 'F' || n == '7' || n == '|' {
		if n != '.' {
			must['n'] = true
		}
		options['n'] = true
	}
	if e == '.' || e == 'J' || e == '7' || e == '-' {
		if e != '.' {
			must['e'] = true
		}
		options['e'] = true
	}
	if s == '.' || s == 'L' || s == 'J' || s == '|' {
		if s != '.' {
			must['s'] = true
		}
		options['s'] = true
	}
	if w == '.' || w == 'F' || w == 'L' || w == '-' {
		if w != '.' {
			must['w'] = true
		}
		options['w'] = true
	}

	check1 := options
	check2 := options
	if len(must) > 2 {
		return nil
	}
	if len(must) >= 1 {
		check1 = must
	}
	if len(must) == 2 {
		check2 = must
	}
	if len(options) < 2 {
		return nil
	}

	res := []rune{}
	if (check1['n'] && check2['e']) || (check2['n'] && check1['e']) {
		res = append(res, 'L')
	}
	if (check1['n'] && check2['s']) || (check2['n'] && check1['s']) {
		res = append(res, '|')
	}
	if (check1['n'] && check2['w']) || (check2['n'] && check1['w']) {
		res = append(res, 'J')
	}
	if (check1['e'] && check2['s']) || (check2['e'] && check1['s']) {
		res = append(res, 'F')
	}
	if (check1['e'] && check2['w']) || (check2['e'] && check1['w']) {
		res = append(res, '-')
	}
	if (check1['s'] && check2['w']) || (check2['s'] && check1['w']) {
		res = append(res, '7')
	}
	return res
}

func calculateMatrix(m [][]rune) int {
	res := 0
	for y, line := range m {
		for x, char := range line {
			f := (1 + y + (x * 1000))
			switch char {
			case '|':
				res += 2 * f
			case '-':
				res += 3 * f
			case 'F':
				res += 5 * f
			case '7':
				res += 7 * f
			case 'L':
				res += 11 * f
			case 'J':
				res += 13 * f
			}
		}
	}
	return res
}

func fillMatrix(m [][]rune) [][]rune {
	changed := true
	for changed {
		changed = false
		for y, line := range m {
			for x, char := range line {
				if char != '.' {
					continue
				}
				options := getOptions(m, x, y)
				if len(options) != 1 {
					continue
				}
				changed = true
				m[y][x] = options[0]

			}
		}
	}

	return m

}

func getSafe(m [][]rune, x, y int) rune {
	if y < 0 || y >= len(m) {
		return '#'
	}
	if x < 0 || x >= len(m[0]) {
		return '#'
	}
	return m[y][x]
}

func stringToMatrix(input string) [][]rune {
	lines := strings.Split(input, "\n")
	res := make([][]rune, len(lines))
	for y, line := range lines {
		res[y] = []rune(line)
	}
	return res
}

func printMatrix(m [][]rune) {
	fmt.Println("------------------")
	for _, l := range m {
		fmt.Println(string(l))
	}
	fmt.Println("------------------")
}
