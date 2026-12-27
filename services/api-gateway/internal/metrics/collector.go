package metrics

import (
	"cmp"
	"math"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	// Window adalah rentang untuk RPS, persentase error, dan latency di ringkasan.
	Window = 5 * time.Minute
	// SampleEvery dan maxPoints: grafik memuat 60 titik, atau 15 menit terakhir.
	SampleEvery = 15 * time.Second
	maxPoints   = 60

	maxSamples   = 8192 // request terakhir yang disimpan untuk menghitung persentil
	maxLatencies = 200  // per endpoint
	maxEndpoints = 300  // sisanya digabung, supaya memori tidak tumbuh tanpa batas
	topEndpoints = 10

	routeHeader = "X-Route" // pola rute dari service, misalnya /api/v1/spaces/:id
	basePath    = "/api/v1/admin/metrics"
)

var buckets = []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000} // ms, untuk histogram Prometheus

type sample struct {
	at     time.Time
	ms     float64
	status int
}

type endpointKey struct{ method, path string }

type endpoint struct {
	hits, clientErrors, serverErrors uint64
	latencies                        []float64 // dipakai melingkar setelah penuh
}

// Collector menyimpan metrik HTTP di memori. Isinya hilang saat gateway restart.
type Collector struct {
	mu        sync.RWMutex
	now       func() time.Time
	started   time.Time
	sampled   time.Time
	total     uint64
	classes   [6]uint64 // indeks = angka pertama status
	sumMS     float64
	histogram []uint64
	samples   []sample
	next      int // posisi sampel tertua setelah samples penuh
	endpoints map[endpointKey]*endpoint
	points    []Point
}

func NewCollector() *Collector { return newCollector(time.Now) }

func newCollector(now func() time.Time) *Collector {
	return &Collector{now: now, started: now(), sampled: now(), histogram: make([]uint64, len(buckets)), endpoints: map[endpointKey]*endpoint{}, points: []Point{}}
}

// HTTPSummary: angka total dihitung sejak gateway menyala, sisanya untuk Window terakhir.
type HTTPSummary struct {
	Total                  uint64  `json:"total_requests"`
	Status2xx              uint64  `json:"status_2xx"`
	Status3xx              uint64  `json:"status_3xx"`
	Status4xx              uint64  `json:"status_4xx"`
	Status5xx              uint64  `json:"status_5xx"`
	RPS                    float64 `json:"rps"`
	ErrorRatePercent       float64 `json:"error_rate_percent"` // hanya 5xx
	ClientErrorRatePercent float64 `json:"client_error_rate_percent"`
	AvgMS                  float64 `json:"avg_ms"`
	P95MS                  float64 `json:"p95_ms"`
	P99MS                  float64 `json:"p99_ms"`
}

// Point adalah satu titik grafik. Latency kosong kalau tidak ada request di rentang itu.
type Point struct {
	At         time.Time `json:"at"`
	RPS        float64   `json:"rps"`
	RPS4xx     float64   `json:"rps_4xx"`
	RPS5xx     float64   `json:"rps_5xx"`
	AvgMS      *float64  `json:"avg_ms"`
	P95MS      *float64  `json:"p95_ms"`
	HeapMB     float64   `json:"heap_mb"`
	Goroutines int       `json:"goroutines"`
}

type Endpoint struct {
	Method       string  `json:"method"`
	Path         string  `json:"path"`
	Hits         uint64  `json:"hits"`
	ClientErrors uint64  `json:"client_errors"`
	ServerErrors uint64  `json:"server_errors"`
	AvgMS        float64 `json:"avg_ms"`
	P95MS        float64 `json:"p95_ms"`
}

func (c *Collector) Observe(method, path string, status int, d time.Duration) {
	ms := MS(d)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total++
	c.classes[min(max(status/100, 0), 5)]++
	c.sumMS += ms
	if i, _ := slices.BinarySearch(buckets, ms); i < len(buckets) {
		c.histogram[i]++
	}
	s := sample{c.now(), ms, status}
	if len(c.samples) < maxSamples {
		c.samples = append(c.samples, s)
	} else {
		c.samples[c.next] = s
		c.next = (c.next + 1) % maxSamples
	}

	key := endpointKey{method, path}
	e := c.endpoints[key]
	if e == nil {
		if len(c.endpoints) >= maxEndpoints {
			key = endpointKey{"*", "*"}
		}
		if e = c.endpoints[key]; e == nil {
			e = &endpoint{}
			c.endpoints[key] = e
		}
	}
	if len(e.latencies) < maxLatencies {
		e.latencies = append(e.latencies, ms)
	} else {
		e.latencies[e.hits%maxLatencies] = ms
	}
	e.hits++
	switch {
	case status >= 500:
		e.serverErrors++
	case status >= 400:
		e.clientErrors++
	}
}

type windowStats struct {
	n, n4, n5 int
	seconds   float64
	avg       float64
	sorted    []float64
}

// since menghitung request sejak from. Pemanggil memegang lock.
func (c *Collector) since(from time.Time) (w windowStats) {
	sum := 0.0
	for i := range c.samples { // dari yang terbaru
		s := c.samples[(c.next+len(c.samples)-1-i)%len(c.samples)]
		if !s.at.After(from) {
			break
		}
		if i == maxSamples-1 { // Sampel yang lebih tua sudah tertimpa, jadi rentangnya dipersempit supaya RPS tetap benar.
			from = s.at
		}
		w.n++
		sum += s.ms
		w.sorted = append(w.sorted, s.ms)
		switch {
		case s.status >= 500:
			w.n5++
		case s.status >= 400:
			w.n4++
		}
	}
	if from.Before(c.started) {
		from = c.started
	}
	w.seconds = max(c.now().Sub(from).Seconds(), 1)
	slices.Sort(w.sorted)
	if w.n > 0 {
		w.avg = sum / float64(w.n)
	}
	return w
}

// percentile memakai nearest-rank: nilai terkecil yang tidak dilampaui p persen data.
func percentile(sorted []float64, p int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[(len(sorted)*p+99)/100-1]
}

func (c *Collector) Summary() HTTPSummary {
	c.mu.RLock()
	defer c.mu.RUnlock()
	w := c.since(c.now().Add(-Window))
	percent := func(n int) float64 { return round(float64(n) * 100 / float64(max(w.n, 1))) }
	return HTTPSummary{
		Total: c.total, Status2xx: c.classes[2], Status3xx: c.classes[3], Status4xx: c.classes[4], Status5xx: c.classes[5],
		RPS: round(float64(w.n) / w.seconds), ErrorRatePercent: percent(w.n5), ClientErrorRatePercent: percent(w.n4),
		AvgMS: round(w.avg), P95MS: round(percentile(w.sorted, 95)), P99MS: round(percentile(w.sorted, 99)),
	}
}

// Sample menambah satu titik grafik untuk rentang sejak titik sebelumnya.
func (c *Collector) Sample(heapMB float64, goroutines int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	w := c.since(c.sampled)
	c.sampled = c.now()
	rate := func(n int) float64 { return round(float64(n) / w.seconds) }
	p := Point{At: c.sampled.UTC(), RPS: rate(w.n), RPS4xx: rate(w.n4), RPS5xx: rate(w.n5), HeapMB: round(heapMB), Goroutines: goroutines}
	if w.n > 0 {
		avg, p95 := round(w.avg), round(percentile(w.sorted, 95))
		p.AvgMS, p.P95MS = &avg, &p95
	}
	if len(c.points) == maxPoints {
		c.points = slices.Delete(c.points, 0, 1)
	}
	c.points = append(c.points, p)
}

func (c *Collector) Points() []Point {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]Point{}, c.points...)
}

// Endpoints mengurutkan dari yang paling sering diakses.
func (c *Collector) Endpoints() []Endpoint {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Endpoint, 0, len(c.endpoints))
	for k, e := range c.endpoints {
		sorted, sum := slices.Sorted(slices.Values(e.latencies)), 0.0
		for _, ms := range sorted {
			sum += ms
		}
		out = append(out, Endpoint{k.method, k.path, e.hits, e.clientErrors, e.serverErrors, round(sum / float64(len(sorted))), round(percentile(sorted, 95))})
	}
	return sorted(out, func(e Endpoint) float64 { return float64(e.Hits) })
}

// sorted mengurutkan dari nilai terbesar; yang nilainya sama diurutkan menurut path supaya urutannya tetap.
func sorted(list []Endpoint, by func(Endpoint) float64) []Endpoint {
	list = slices.Clone(list)
	slices.SortFunc(list, func(a, b Endpoint) int {
		return cmp.Or(cmp.Compare(by(b), by(a)), strings.Compare(a.Path, b.Path), strings.Compare(a.Method, b.Method))
	})
	return list
}

func round(v float64) float64 { return math.Round(v*100) / 100 }

// Middleware mencatat setiap request, kecuali health check dan pembacaan metrik itu sendiri.
// Path yang dicatat adalah pola rute dari service, bukan URL aslinya, jadi ID tidak ikut tersimpan.
func (c *Collector) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions || r.URL.Path == "/health" || strings.HasPrefix(r.URL.Path, basePath) {
			next.ServeHTTP(w, r)
			return
		}
		rec, start, finished := &recorder{ResponseWriter: w}, c.now(), false
		defer func() {
			if rec.status == 0 {
				rec.begin(http.StatusOK)
				if !finished { // panic; jawaban 500 ditulis logger.
					rec.status = http.StatusInternalServerError
				}
			}
			path := rec.route
			if path == "" { // Ditolak gateway sebelum sampai ke service.
				path = "/*"
				if rc := chi.RouteContext(r.Context()); rc != nil && rc.RoutePattern() != "" {
					path = rc.RoutePattern()
				}
			}
			c.Observe(r.Method, path, rec.status, c.now().Sub(start))
		}()
		next.ServeHTTP(rec, r)
		finished = true
	})
}

type recorder struct {
	http.ResponseWriter
	status int
	route  string
}

// begin mencatat status dan pola rute, lalu membuang header internalnya sebelum jawaban dikirim.
func (w *recorder) begin(status int) {
	w.status, w.route = status, w.Header().Get(routeHeader)
	w.Header().Del(routeHeader)
}

func (w *recorder) WriteHeader(status int) {
	if w.status == 0 && status >= 200 {
		w.begin(status)
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *recorder) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *recorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }
