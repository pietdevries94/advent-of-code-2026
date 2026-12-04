package adventofcode2026

func D3p1(input string) int {
	matrix := inputToMatrix(input)
	squaresFound := 0
	maxX := len(matrix)
	maxY := len(matrix[0])

	for x := range maxX - 1 {
		for y := range maxY - 1 {
			if matrix[x][y] == 0 {
				continue
			}
			maxOffset := maxX - x
			if maxYOffset := maxY - y; maxYOffset < maxOffset {
				maxOffset = maxYOffset
			}

			for offset := range maxOffset {
				if offset > 0 && matrix[x][y+offset] == 1 && matrix[x+offset][y] == 1 && matrix[x+offset][y+offset] == 1 {
					squaresFound += 1
				}
			}
		}
	}

	return squaresFound
}

func inputToMatrix(input string) [][]int {
	res := [][]int{}
	line := []int{}

	for _, r := range input {
		switch r {
		case '\n':
			res = append(res, line)
			line = []int{}
		case '#':
			line = append(line, 1)
		default:
			line = append(line, 0)
		}
	}

	if len(line) > 0 {
		res = append(res, line)
	}
	return res
}
