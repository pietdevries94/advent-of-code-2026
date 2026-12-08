package adventofcode2026

func D8(seed string, offset, length int) string {
	s := []rune(seed)
	for i := 0; len(s) < (offset + length); i++ {
		for j := i * 2; j >= i; j-- {
			s = append(s, s[j])
		}
	}
	return string(s[offset-1 : offset-1+length])
}
