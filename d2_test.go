package adventofcode2026

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestD2p1Sample(t *testing.T) {
	assert.Equal(t, 16, D2p1(`obbvb`))
	assert.Equal(t, 11, D2p1(`roygbv`))
	assert.Equal(t, 30, D2p1(`vbgyor`))
	assert.Equal(t, 35, D2p1(`vvvvvv`))
}

func TestD2p1Real(t *testing.T) {
	b, _ := os.ReadFile("./d2.txt")
	input := strings.TrimSuffix(string(b), "\n")
	assert.Equal(t, 3384, D2p1(input))
}

func TestD2p2Sample(t *testing.T) {
	assert.Equal(t, 33, D2p2(`vrvbvg`))
	assert.Equal(t, 55, D2p2(`groovyyoyo`))
	assert.Equal(t, 103, D2p2(`roygbvroygbvroygbv`))
}

func TestD2p2Real(t *testing.T) {
	b, _ := os.ReadFile("./d2.txt")
	input := strings.TrimSuffix(string(b), "\n")
	assert.Equal(t, 5587, D2p2(input))
}
