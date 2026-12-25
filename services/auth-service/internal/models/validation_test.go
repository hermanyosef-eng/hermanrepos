package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeEmail(t *testing.T) {
	for in, ok := range map[string]bool{
		" Raka@Mail.com ": true, "a.b+tag@mail.co.id": true,
		"": false, "raka": false, "raka@": false, "@mail.com": false, "Raka <raka@mail.com>": false, "a b@mail.com": false,
	} {
		got, valid := NormalizeEmail(in)
		assert.Equal(t, ok, valid, in)
		if ok {
			assert.Equal(t, strings.ToLower(strings.TrimSpace(in)), got)
		}
	}
}

func TestValidPassword(t *testing.T) {
	for n, ok := range map[int]bool{0: false, 7: false, 8: true, 72: true, 73: false} {
		assert.Equal(t, ok, ValidPassword(strings.Repeat("a", n)), "%d karakter", n)
	}
	assert.False(t, ValidPassword(strings.Repeat("é", 40)), "batas bcrypt dihitung dalam byte, bukan huruf")
}
