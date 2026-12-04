package adventofcode2026

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestD1p1Sample(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	assert.Equal(t, 186276, D1p1(input))
}

func TestD1p1Real(t *testing.T) {
	b, _ := os.ReadFile("./d1.txt")

	assert.Equal(t, 39288496, D1p1(string(b)))
}
func TestD1p2Sample(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	assert.Equal(t, 193050, D1p2(input))
}

func TestD1p2Real(t *testing.T) {
	b, _ := os.ReadFile("./d1.txt")

	assert.Equal(t, 102181716, D1p2(string(b)))
}
