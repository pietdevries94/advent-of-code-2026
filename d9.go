package adventofcode2026

import (
	"fmt"
	"strings"
)

func D9p1(input string) int {
	m := stringToMatrix(input)
	// printMatrix(m)

	m = fillMatrix(m)
	// printMatrix(m)

	return calculateMatrix(m)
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
				// get neigbours
				n := getSafe(m, x, y-1)
				e := getSafe(m, x+1, y)
				s := getSafe(m, x, y+1)
				w := getSafe(m, x-1, y)

				options := []rune{}
				must := []rune{}
				if n == '.' || n == 'F' || n == '7' || n == '|' {
					if n != '.' {
						must = append(must, 'n')
					}
					options = append(options, 'n')
				}
				if e == '.' || e == 'J' || e == '7' || e == '-' {
					if e != '.' {
						must = append(must, 'e')
					}
					options = append(options, 'e')
				}
				if s == '.' || s == 'L' || s == 'J' || s == '|' {
					if s != '.' {
						must = append(must, 's')
					}
					options = append(options, 's')
				}
				if w == '.' || w == 'F' || w == 'L' || w == '-' {
					if w != '.' {
						must = append(must, 'w')
					}
					options = append(options, 'w')
				}

				if len(must) == 2 {
					options = must
				}
				if len(options) != 2 {
					continue
				}
				changed = true

				switch options[0] {
				case 'n':
					switch options[1] {
					case 'e':
						m[y][x] = 'L'
					case 's':
						m[y][x] = '|'
					case 'w':
						m[y][x] = 'J'
					}
				case 'e':
					switch options[1] {
					case 's':
						m[y][x] = 'F'
					case 'w':
						m[y][x] = '-'
					}
				case 's':
					m[y][x] = '7'
				}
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
