package adventofcode2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestApplyButton(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(9, ConvertButton("9")(0))
	assert.Equal(99, ConvertButton("9")(9))

	assert.Equal(0, ConvertButton("*9")(0))
	assert.Equal(81, ConvertButton("*9")(9))

	assert.Equal(0, ConvertButton("/9")(0))
	assert.Equal(9, ConvertButton("/9")(81))
	assert.Equal(2, ConvertButton("/9")(20))

	assert.Equal(155354, ConvertButton("2->5")(122324))
	assert.Equal(122324, ConvertButton("6->5")(122324))

	assert.Equal(173, ConvertButton("oct")(123))
	assert.Equal(255, ConvertButton("oct")(173))

	assert.Equal(17, ConvertButton("bksp")(173))
	assert.Equal(0, ConvertButton("bksp")(0))
	assert.Equal(0, ConvertButton("bksp")(9))
}

func TestD5p1Sample(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(4268, D5p1("[9] [*9] [/2] [1->9] [oct] [bksp]"))
}

func TestD5p1Real(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(20946, D5p1("[/3] [*9] [1->9] [*6] [bksp] [oct] [3] [0->9] [6]"))
}

func TestD5p2Sample(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(35332647, D5p2("[9] [*9] [/2] [1->9] [oct] [bksp]"))
}

func TestD5p2Real(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(38466243, D5p2("[/3] [*9] [1->9] [*6] [bksp] [oct] [3] [0->9] [6]"))
}
