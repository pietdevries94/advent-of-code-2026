package adventofcode2026

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestD9p1Sample(t *testing.T) {
	assert := assert.New(t)

	input := `...#..
......
F...F.
L..7..
......
...#..`
	assert.Equal(290521, D9p1(input))

	input = `F-7
|#|
L-J`
	assert.Equal(50104, D9p1(input))

	input = `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`
	assert.Equal(1853455, D9p1(input))
}

func TestD9p1Real(t *testing.T) {
	assert := assert.New(t)

	b, _ := os.ReadFile("./d9.txt")
	input := strings.TrimSuffix(string(b), "\n")
	assert.Equal(8086139415, D9p1(input))
}
