package services

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Akun terkunci setelah maxLoginFailures password salah beruntun, dan terbuka sendiri setelah loginLockout. Login yang berhasil
// mengulang hitungannya dari nol.
const (
	maxLoginFailures = 5
	loginLockout     = 15 * time.Minute
)

var ErrThrottled = errors.New("terlalu banyak percobaan gagal")

// throttle menghitung percobaan per kunci. Hitungannya hilang window setelah percobaan terakhir. Selalu dicatat di memori; kalau
// Redis dipasang juga dicatat di sana, supaya bertahan setelah restart dan berlaku untuk semua instance. Redis yang mati tidak
// membuka kunci yang sudah tercatat di instance ini.
type throttle struct {
	limit  int
	window time.Duration
	now    func() time.Time

	rdb    redis.UniversalClient
	prefix string

	mu     sync.Mutex
	bucket map[string]bucket
}

type bucket struct {
	used  int
	until time.Time
}

func newThrottle(limit int, window time.Duration) *throttle {
	return &throttle{limit: limit, window: window, now: time.Now, bucket: map[string]bucket{}}
}

// UseRedis memindahkan hitungan percobaan ke Redis.
func (a *Auth) UseRedis(rdb redis.UniversalClient) {
	a.failures.rdb, a.failures.prefix = rdb, "lock:login:"
	a.codes.rdb, a.codes.prefix = rdb, "lock:code:"
	a.pins.rdb, a.pins.prefix = rdb, "lock:pin:"
}

func redisContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 500*time.Millisecond)
}

// used harus dipanggil dengan mu terkunci.
func (t *throttle) used(key string) int {
	if b := t.bucket[key]; t.now().Before(b.until) {
		return b.used
	}
	return 0
}

func (t *throttle) blocked(key string) bool {
	t.mu.Lock()
	local := t.used(key)
	t.mu.Unlock()
	if local >= t.limit || t.rdb == nil {
		return local >= t.limit
	}
	ctx, cancel := redisContext()
	defer cancel()
	n, err := t.rdb.Get(ctx, t.prefix+key).Int()
	if err != nil && !errors.Is(err, redis.Nil) {
		slog.Error("redis tidak bisa dibaca, memakai hitungan di memori", "err", err)
	}
	return n >= t.limit
}

func (t *throttle) add(key string) {
	t.mu.Lock()
	if len(t.bucket) >= 10_000 { // Batas memori: buang yang sudah pulih.
		for k := range t.bucket {
			if t.used(k) == 0 {
				delete(t.bucket, k)
			}
		}
	}
	t.bucket[key] = bucket{t.used(key) + 1, t.now().Add(t.window)}
	t.mu.Unlock()
	if t.rdb == nil {
		return
	}
	ctx, cancel := redisContext()
	defer cancel()
	if _, err := t.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Incr(ctx, t.prefix+key)
		p.Expire(ctx, t.prefix+key, t.window)
		return nil
	}); err != nil {
		slog.Error("redis tidak bisa ditulis", "err", err)
	}
}

// take mencatat satu percobaan dan memberi tahu apakah masih dalam batas. Pencatatan dan pengecekannya satu langkah, jadi
// percobaan paralel tidak bisa melewati batas.
func (t *throttle) take(key string) bool {
	t.mu.Lock()
	local := t.used(key)
	if local < t.limit {
		t.bucket[key] = bucket{local + 1, t.now().Add(t.window)}
	}
	t.mu.Unlock()
	if local >= t.limit || t.rdb == nil {
		return local < t.limit
	}
	ctx, cancel := redisContext()
	defer cancel()
	var n *redis.IntCmd
	if _, err := t.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		n = p.Incr(ctx, t.prefix+key)
		p.Expire(ctx, t.prefix+key, t.window)
		return nil
	}); err != nil {
		slog.Error("redis tidak bisa ditulis, memakai hitungan di memori", "err", err)
		return true
	}
	return n.Val() <= int64(t.limit)
}

func (t *throttle) clear(key string) {
	t.mu.Lock()
	delete(t.bucket, key)
	t.mu.Unlock()
	if t.rdb == nil {
		return
	}
	ctx, cancel := redisContext()
	defer cancel()
	if err := t.rdb.Del(ctx, t.prefix+key).Err(); err != nil {
		slog.Error("redis tidak bisa ditulis", "err", err)
	}
}
