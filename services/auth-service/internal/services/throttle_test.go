package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestThrottle(t *testing.T) {
	now := time.Now()
	th := newThrottle(3, time.Minute)
	th.now = func() time.Time { return now }
	for range 3 {
		assert.False(t, th.blocked("a"))
		th.add("a")
	}
	assert.True(t, th.blocked("a"))
	assert.False(t, th.blocked("b"), "akun lain tidak ikut tertahan")
	now = now.Add(time.Minute)
	assert.False(t, th.blocked("a"), "satu percobaan terbuka lagi setelah satu menit")
	th.add("a")
	assert.True(t, th.blocked("a"))
}
