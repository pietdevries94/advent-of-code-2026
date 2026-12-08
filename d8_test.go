package adventofcode2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestD8p1Sample(t *testing.T) {
	assert.Equal(t, "dceacbed", D8("abcde", 60, 8))
}

func TestD8p1Real(t *testing.T) {
	assert.Equal(t, "hnnrsmtrnbhrpsmh", D8("ntrhmspb", 1383, 16))
}

func TestD8p2Real(t *testing.T) {
	assert.Equal(t, "shmtrnbpprhmtbps", D8("ntrhmspb", 100000000001383, 16))
}
