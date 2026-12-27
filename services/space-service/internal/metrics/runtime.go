// Package metrics mengukur kondisi service. runtime.go sama persis di api-gateway, auth-service, space-service, dan booking-service
// (dijaga TestRuntimeSamaDiSemuaService).
package metrics

import (
	"runtime"
	"time"
)

const (
	StatusOK      = "OK"
	StatusDown    = "DOWN"
	StatusUnknown = "UNKNOWN" // service-nya sendiri tidak menjawab

	bytesPerMB = 1 << 20
)

var started = time.Now()

// Report adalah jawaban GET /internal/metrics.
type Report struct {
	Runtime Runtime `json:"runtime"`
	DB      *DB     `json:"db"` // kosong untuk service tanpa database
}

type Runtime struct {
	UptimeSeconds int64   `json:"uptime_seconds"`
	Goroutines    int     `json:"goroutines"`
	HeapAllocMB   float64 `json:"heap_alloc_mb"`
	SysMB         float64 `json:"sys_mb"`
	GCCount       uint32  `json:"gc_count"`
}

type DB struct {
	Status string  `json:"status"`
	PingMS float64 `json:"ping_ms"`
	Open   int32   `json:"open"`
	InUse  int32   `json:"in_use"`
	Idle   int32   `json:"idle"`
	Max    int32   `json:"max"`
}

func ReadRuntime() Runtime {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return Runtime{int64(time.Since(started).Seconds()), runtime.NumGoroutine(), float64(m.HeapAlloc) / bytesPerMB, float64(m.Sys) / bytesPerMB, m.NumGC}
}

// MS mengubah durasi menjadi milidetik dengan pecahan.
func MS(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
