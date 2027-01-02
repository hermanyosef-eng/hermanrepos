package services

import (
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	assert.False(t, th.blocked("a"), "terbuka lagi setelah waktunya lewat")
}

func TestThrottleRedisBertahanSetelahRestart(t *testing.T) {
	server := miniredis.RunT(t)
	start := func() *throttle {
		th := newThrottle(2, time.Minute)
		th.rdb, th.prefix = redis.NewClient(&redis.Options{Addr: server.Addr()}), "uji:"
		return th
	}
	first := start()
	first.add("a")
	first.add("a")
	assert.True(t, start().blocked("a"), "instance baru membaca hitungan yang sama")
	server.FastForward(time.Minute)
	assert.False(t, start().blocked("a"))
	start().add("b")
	start().clear("b")
	assert.False(t, start().blocked("b"))
}

func TestKunciRedisTidakMemuatIsiAsli(t *testing.T) {
	server := miniredis.RunT(t)
	th := newThrottle(2, time.Minute)
	th.rdb, th.prefix, th.secret = redis.NewClient(&redis.Options{Addr: server.Addr()}), "lock:login:", []byte("rahasia-uji")
	th.add("?orang@contoh.test")
	require.Len(t, server.Keys(), 1)
	assert.Regexp(t, "^lock:login:[0-9a-f]{64}$", server.Keys()[0])
	assert.True(t, th.take("?orang@contoh.test"))
	assert.Len(t, server.Keys(), 1, "kunci yang sama untuk masukan yang sama")
}
