package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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
	// secret menyamarkan nama kunci di Redis.
	secret []byte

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
	for t, prefix := range map[*throttle]string{a.failures: "lock:login:", a.codes: "lock:code:", a.pins: "lock:pin:"} {
		t.rdb, t.prefix, t.secret = rdb, prefix, []byte(a.cfg.JWTSecret)
	}
}

// redisKey menyamarkan isi kunci. Untuk akun yang tidak ada, isinya adalah ketikan di kolom login (email, atau malah password yang
// salah kolom), yang tidak boleh tersimpan apa adanya di Redis maupun berkas AOF-nya. HMAC, supaya tidak bisa ditebak dari daftar email.
func (t *throttle) redisKey(key string) string {
	mac := hmac.New(sha256.New, t.secret)
	mac.Write([]byte(key))
	return t.prefix + hex.EncodeToString(mac.Sum(nil))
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
	n, err := t.rdb.Get(ctx, t.redisKey(key)).Int()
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
		p.Incr(ctx, t.redisKey(key))
		p.Expire(ctx, t.redisKey(key), t.window)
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
		n = p.Incr(ctx, t.redisKey(key))
		p.Expire(ctx, t.redisKey(key), t.window)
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
	if err := t.rdb.Del(ctx, t.redisKey(key)).Err(); err != nil {
		slog.Error("redis tidak bisa ditulis", "err", err)
	}
}
