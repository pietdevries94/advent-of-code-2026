package adventofcode2026

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestD6p1Sample(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	assert.Equal(t, 6, D6p1(input))
}

func TestD6p1Real(t *testing.T) {
	b, _ := os.ReadFile("./d6.txt")
	input := strings.TrimSuffix(string(b), "\n")
	assert.Equal(t, 827, D6p1(input))
}

func TestD6p2Sample(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

	orientation := map[int][]int{
		1: {11, 20},
		2: {10, 22},
		3: {12, 20},
	}
	assert.Equal(t, []int{12, 22}, D6p2(input, orientation, 7))
}

func TestD6p2Real(t *testing.T) {
	b, _ := os.ReadFile("./d6.txt")
	input := strings.TrimSuffix(string(b), "\n")

	orientation := map[int][]int{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	assert.Equal(t, []int{43, 36}, D6p2(input, orientation, 2026))
}
