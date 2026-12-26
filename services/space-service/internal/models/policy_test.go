package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPolicyInput(t *testing.T) {
	var in PolicyInput
	assert.Empty(t, in.Validate())
	assert.Equal(t, defaultPolicy.Input(), in, "space baru tanpa kebijakan memakai bawaannya")

	in = PolicyInput{}
	in.Fill(Policy{2, 7, 25})
	assert.Equal(t, Policy{2, 7, 25}.Input(), in, "kolom yang tidak dikirim tetap")

	for _, tc := range []struct {
		p    Policy
		errs int
	}{{Policy{1, 0, 0}, 0}, {Policy{60, 60, 100}, 0}, {Policy{1, 3, 33.33}, 0}, {Policy{0, -1, 101}, 3}, {Policy{61, 61, -1}, 3}, {Policy{1, 1, 33.333}, 1}} {
		in := tc.p.Input()
		assert.Len(t, in.Validate(), tc.errs, "%+v", tc.p)
	}
}
