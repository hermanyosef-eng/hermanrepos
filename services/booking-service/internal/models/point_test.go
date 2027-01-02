package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKoordinat(t *testing.T) {
	at := func(v float64) *float64 { return &v }
	assert.True(t, ValidPoint(nil, nil))
	assert.True(t, ValidPoint(at(-6.2), at(106.8)))
	assert.False(t, ValidPoint(at(-6.2), nil))
	assert.False(t, ValidPoint(at(91), at(0)))
	assert.False(t, ValidPoint(at(0), at(181)))
}
