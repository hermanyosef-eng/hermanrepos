package services

import (
	"errors"
	"sync"
	"time"
)

// maxLoginFailures: percobaan gagal beruntun per akun. Setelah habis, satu percobaan baru dibuka tiap menit, jadi password
// tidak bisa ditebak dari banyak alamat IP sekaligus, dan pemilik akun tidak terkunci permanen.
const maxLoginFailures = 10

var ErrThrottled = errors.New("terlalu banyak percobaan gagal")

// throttle adalah token bucket di memori. Isinya per proses; pakai Redis kalau auth-service dijalankan lebih dari satu.
type throttle struct {
	mu     sync.Mutex
	burst  float64
	every  time.Duration
	now    func() time.Time
	bucket map[string]bucket
}

type bucket struct {
	used float64
	at   time.Time
}

func newThrottle(burst int, every time.Duration) *throttle {
	return &throttle{burst: float64(burst), every: every, now: time.Now, bucket: map[string]bucket{}}
}

func (t *throttle) used(key string) float64 {
	b := t.bucket[key]
	return max(0, b.used-float64(t.now().Sub(b.at))/float64(t.every))
}

func (t *throttle) blocked(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.used(key)+1 > t.burst
}

func (t *throttle) add(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.bucket) >= 10_000 { // Batas memori: buang yang sudah pulih.
		for k := range t.bucket {
			if t.used(k) == 0 {
				delete(t.bucket, k)
			}
		}
	}
	t.bucket[key] = bucket{min(t.used(key)+1, t.burst), t.now()}
}

func (t *throttle) clear(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.bucket, key)
}
