package adventofcode2026

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestD3p1Sample(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(1, D3p1(`#...#
.....
.....
.....
#...#`))
	assert.Equal(1, D3p1(`.#..#
.....
.....
.#..#
.....`))
	assert.Equal(1, D3p1(`.....
.....
.##..
.##..
.....`))
	assert.Equal(2, D3p1(`#..#
.##.
.##.
#..#`))

	assert.Equal(30, D3p1(`#####
#####
#####
#####
#####`))
}

func TestD3p1Real(t *testing.T) {
	b, _ := os.ReadFile("./d3.txt")
	input := strings.TrimSuffix(string(b), "\n")
	assert.Equal(t, 306, D3p1(input))
}

func TestD3p2Sample(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(1, D3p2(`#...#
.....
.....
.....
#...#`))

	assert.Equal(1, D3p2(`.#...
....#
.....
#....
...#.`))

	assert.Equal(1, D3p2(`..#..
.....
#...#
.....
..#..`))

	assert.Equal(6, D3p2(`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`))

	assert.Equal(5, D3p2(`#.###
.##.#
##.##
.#.#.
.##.#`))

	assert.Equal(196, D3p2(`#######
#######
#######
#######
#######
#######
#######`))
}

func TestD3p2Real(t *testing.T) {
	b, _ := os.ReadFile("./d3.txt")
	input := strings.TrimSuffix(string(b), "\n")
	assert.Equal(t, 1254, D3p2(input))
}
