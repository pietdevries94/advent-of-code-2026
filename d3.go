package adventofcode2026

func D3p1(input string) int {
	matrix := inputToMatrix(input)
	squaresFound := 0
	maxX := len(matrix)
	maxY := len(matrix[0])

	for x := range maxX {
		for y := range maxY {
			if !matrix[x][y] {
				continue
			}
			maxOffset := min(maxX-x, maxY-y)

			for offset := range maxOffset {
				if offset > 0 && matrix[x][y+offset] && matrix[x+offset][y] && matrix[x+offset][y+offset] {
					squaresFound += 1
				}
			}
		}
	}

	return squaresFound
}

func inputToMatrix(input string) [][]bool {
	res := [][]bool{}
	line := []bool{}

	for _, r := range input {
		switch r {
		case '\n':
			res = append(res, line)
			line = []bool{}
		case '#':
			line = append(line, true)
		default:
			line = append(line, false)
		}
	}

	if len(line) > 0 {
		res = append(res, line)
	}
	return res
}

func D3p2(input string) int {
	matrix := inputToMatrix(input)
	safeMatrix := makeSafeMatrix(matrix)
	squaresFound := 0
	maxX := len(matrix)
	maxY := len(matrix[0])

	for x := range maxX {
		for y := range maxY {
			if !safeMatrix(x, y) {
				continue
			}
			maxOffset := min(maxX-x, maxY-y)

			for offset := range maxOffset {
				maxRotate := min(maxX-x-offset, y+1)
				for rotate := range maxRotate {
					if offset > 0 && safeMatrix(x+rotate, y+offset) && safeMatrix(x+offset, y-rotate) && safeMatrix(x+offset+rotate, y+offset-rotate) {
						squaresFound += 1
					}
				}
			}
		}
	}

	return squaresFound
}

func makeSafeMatrix(matrix [][]bool) func(x, y int) bool {
	return func(x, y int) bool {
		if x < 0 || y < 0 || x >= len(matrix) || y >= len(matrix[x]) {
			return false
		}
		return matrix[x][y]
	}
}
