package adventofcode2026

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestD7p1Sample(t *testing.T) {
	input := `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

	assert.Equal(t, []int{10185, 13797}, D7(input, "SHOVEL"))
}

func TestD7p1Real(t *testing.T) {
	b, _ := os.ReadFile("./d7.txt")
	input := strings.TrimSuffix(string(b), "\n")
	assert.Equal(t, []int{19154, 14022}, D7(input, "SHOVEL"))
}

func TestD7p2Real(t *testing.T) {
	b, _ := os.ReadFile("./d7.txt")
	input := strings.TrimSuffix(string(b), "\n")
	assert.Equal(t, []int{19154, 14022}, D7(input, "X"))
}
