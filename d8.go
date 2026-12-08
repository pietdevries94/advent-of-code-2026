package adventofcode2026

func D8(seed string, offset, length int) string {
	res := make([]byte, length)
	for i := range length {
		res[i] = getCharForPos(seed, offset+i)
	}

	return string(res)
}

func getCharForPos(seed string, pos int) byte {
	i := pos - 1
	for i >= len(seed) {
		i = getIForPos(seed, i)
	}
	return seed[i]
}

func getIForPos(seed string, pos int) int {
	i := 0
	res := 0
	last := 0
	for i = 0; res <= pos; i++ {
		last = res
		res = len(seed) + i*(i+1)/2
	}
	i -= 2
	res = last

	return 2*i - pos + res
}
