package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizePhone(t *testing.T) {
	for _, tc := range []struct{ country, in, want string }{
		{"ID", "0812 3456 7890", "+6281234567890"},
		{"ID", "+62 812-3456-7890", "+6281234567890"},
		{"ID", "+62 (0)812 3456 7890", "+6281234567890"},
		{"ID", "6281234567890", "+6281234567890"},
		{"AU", "0412 345 678", "+61412345678"},
		{"JP", "090-1234-5678", "+819012345678"},
		{"JP", "+6281234567890", ""},
		{"ID", "+81 90 1234 5678", ""},
		{"AU", "+61 412", ""},
		{"ID", "+62812345678901234", ""},
		{"US", "+1 555 010 0100", ""},
		{"ID", "+62٨١٢٣٤٥٦٧٨٩", ""},
	} {
		got, problem := NormalizePhone(tc.country, tc.in)
		assert.Equal(t, tc.want == "", problem != "", "%s %s: %s", tc.country, tc.in, problem)
		if tc.want != "" {
			assert.Equal(t, tc.want, got)
		}
	}
}
