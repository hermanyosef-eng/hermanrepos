package metrics

import (
	"bytes"
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

// clock adalah jam palsu, supaya latency dan RPS bisa diperiksa tepat.
type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newTest() (*clock, *Collector) {
	k := &clock{time.Date(2026, 12, 27, 3, 0, 0, 0, time.UTC)}
	return k, newCollector(k.now)
}

func TestMiddlewareMencatatStatusDanLatency(t *testing.T) {
	k, c := newTest()
	r := chi.NewRouter()
	r.Use(c.Middleware)
	r.HandleFunc("/api/v1/spaces/{id}", func(w http.ResponseWriter, r *http.Request) {
		ms, _ := strconv.Atoi(r.URL.Query().Get("ms"))
		status, _ := strconv.Atoi(r.URL.Query().Get("status"))
		k.t = k.t.Add(time.Duration(ms) * time.Millisecond)
		if r.URL.Query().Has("route") {
			w.Header().Set(routeHeader, "/api/v1/spaces/:slug")
		}
		if status != 200 { // 200 ditulis otomatis oleh net/http
			w.WriteHeader(status)
		}
	})
	r.Get("/api/v1/panic", func(http.ResponseWriter, *http.Request) { panic("rusak") })
	r.Get("/health", func(http.ResponseWriter, *http.Request) {})
	r.Get(basePath, func(http.ResponseWriter, *http.Request) {})
	do := func(method, target string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		func() {
			defer func() { _ = recover() }()
			r.ServeHTTP(w, httptest.NewRequest(method, target, nil))
		}()
		return w
	}
	// Latency 1 sampai 100 ms: p95 = 95, p99 = 99, rata-rata 50,5.
	for ms := 1; ms <= 100; ms++ {
		status := 200
		if ms > 90 {
			status = 503
		} else if ms > 70 {
			status = 404
		}
		w := do(http.MethodGet, "/api/v1/spaces/ruang-"+strconv.Itoa(ms)+"?route&ms="+strconv.Itoa(ms)+"&status="+strconv.Itoa(status))
		if w.Header().Get(routeHeader) != "" {
			t.Fatal("X-Route sampai ke klien")
		}
	}
	do(http.MethodGet, "/health")
	do(http.MethodGet, basePath)
	do(http.MethodOptions, "/api/v1/spaces/x?status=204")

	k.t = c.started.Add(100 * time.Second)
	s := c.Summary()
	want := HTTPSummary{Total: 100, Status2xx: 70, Status4xx: 20, Status5xx: 10, RPS: 1, ErrorRatePercent: 10, ClientErrorRatePercent: 20, AvgMS: 50.5, P95MS: 95, P99MS: 99}
	if s != want {
		t.Errorf("ringkasan\n%+v, seharusnya\n%+v", s, want)
	}
	if e := c.Endpoints(); len(e) != 1 || e[0] != (Endpoint{"GET", "/api/v1/spaces/:slug", 100, 20, 10, 50.5, 95}) {
		t.Errorf("semua ID harus digabung menjadi satu pola: %+v", e)
	}

	do(http.MethodGet, "/api/v1/panic")
	do(http.MethodGet, "/api/v1/spaces/rahasia?status=401") // ditolak gateway: memakai pola chi
	paths := map[string]Endpoint{}
	for _, e := range c.Endpoints() {
		paths[e.Path] = e
	}
	if paths["/api/v1/panic"].ServerErrors != 1 || paths["/api/v1/spaces/{id}"].ClientErrors != 1 {
		t.Errorf("panic atau penolakan gateway tidak tercatat: %+v", paths)
	}

	k.t = k.t.Add(Window + time.Second)
	if s := c.Summary(); s.RPS != 0 || s.P95MS != 0 || s.ErrorRatePercent != 0 || s.Total != 102 {
		t.Errorf("request lama masih dihitung di jendela: %+v", s)
	}
}

func TestPersentil(t *testing.T) {
	for _, tc := range []struct {
		data      []float64
		p95, p99  float64
	}{{nil, 0, 0}, {[]float64{7}, 7, 7}, {[]float64{1, 2}, 2, 2}} {
		if percentile(tc.data, 95) != tc.p95 || percentile(tc.data, 99) != tc.p99 {
			t.Errorf("%v: %v %v", tc.data, percentile(tc.data, 95), percentile(tc.data, 99))
		}
	}
}

func TestGrafikMaksimal60Titik(t *testing.T) {
	k, c := newTest()
	for i := range 75 {
		k.t = k.t.Add(SampleEvery)
		if i == 74 {
			for range 30 {
				c.Observe("GET", "/a", 500, 40*time.Millisecond)
			}
		}
		c.Sample(float64(i), i)
	}
	p := c.Points()
	if len(p) != 60 || p[0].Goroutines != 15 || p[59].Goroutines != 74 {
		t.Fatalf("%d titik, %d sampai %d", len(p), p[0].Goroutines, p[len(p)-1].Goroutines)
	}
	if p[58].P95MS != nil || p[58].RPS != 0 {
		t.Error("rentang tanpa request harus kosong, bukan 0 ms")
	}
	if last := p[59]; last.RPS != 2 || last.RPS5xx != 2 || *last.P95MS != 40 || *last.AvgMS != 40 {
		t.Errorf("titik terakhir: %+v", last)
	}
}

func TestMemoriTerbatas(t *testing.T) {
	k, c := newTest()
	var wg sync.WaitGroup
	for g := range 8 { // sekaligus menguji akses bersamaan
		wg.Go(func() {
			for i := range 2000 {
				c.Observe("GET", "/"+strconv.Itoa(g)+"/"+strconv.Itoa(i), 200, time.Millisecond)
				if i%500 == 0 {
					c.Summary()
					c.Endpoints()
				}
			}
		})
	}
	wg.Wait()
	k.t = k.t.Add(time.Second)
	if len(c.samples) != maxSamples || len(c.endpoints) != maxEndpoints+1 || c.Summary().Total != 16000 {
		t.Errorf("%d sampel, %d endpoint", len(c.samples), len(c.endpoints))
	}
}

func TestMonitorMenggabungkanService(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/metrics" || r.Header.Get("X-Internal-Token") != "token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"runtime":{"uptime_seconds":9,"goroutines":100,"heap_alloc_mb":50,"sys_mb":60,"gc_count":3},"db":{"status":"OK","ping_ms":1.5,"open":4,"in_use":1,"idle":3,"max":10}}}`))
	}))
	defer up.Close()
	broken := httptest.NewServer(http.NotFoundHandler())
	defer broken.Close()

	m := NewMonitor("token", Target{"auth-service", up.URL}, Target{"space-service", up.URL + "/"})
	m.Observe("GET", "/a", 200, 300*time.Millisecond)
	m.Observe("GET", "/b", 200, time.Millisecond)
	m.Observe("GET", "/b", 404, time.Millisecond)
	m.Observe("GET", "/b", 404, time.Millisecond)
	m.Observe("POST", "/c", 500, time.Millisecond)
	o := m.Overview(context.Background())
	if o.DB.Status != StatusOK || o.DB.Open != 8 || o.DB.PingMS != 1.5 || o.Runtime.Goroutines <= 200 || o.Runtime.HeapAllocMB <= 100 || len(o.Services) != 3 {
		t.Errorf("gabungan: %+v %+v", o.DB, o.Runtime)
	}
	if o.TopEndpoints[0].Path != "/b" || o.SlowestEndpoints[0].Path != "/a" || len(o.FailingEndpoints) != 2 || o.FailingEndpoints[0].Path != "/c" {
		t.Errorf("urutan endpoint: %+v %+v %+v", o.TopEndpoints, o.SlowestEndpoints, o.FailingEndpoints)
	}

	m.targets[1].URL = broken.URL
	o = m.Overview(context.Background())
	if o.DB.Status != StatusUnknown || o.Services[2].Status != StatusDown || o.Services[2].Runtime != nil {
		t.Errorf("service mati: %+v", o.Services[2])
	}

	var buf bytes.Buffer
	m.WritePrometheus(context.Background(), &buf)
	for _, line := range []string{
		"# TYPE lockinspace_http_request_duration_seconds histogram", `lockinspace_http_requests_total{class="4xx"} 2`,
		`lockinspace_http_request_duration_seconds_bucket{le="0.005"} 4`, `lockinspace_http_request_duration_seconds_bucket{le="0.5"} 5`,
		`lockinspace_http_request_duration_seconds_bucket{le="+Inf"} 5`, `lockinspace_endpoint_errors_total{method="POST",path="/c",class="5xx"} 1`,
		`lockinspace_up{service="space-service"} 0`, `lockinspace_goroutines{service="auth-service"} 100`, `lockinspace_db_connections{service="auth-service",state="idle"} 3`,
	} {
		if !strings.Contains(buf.String(), line+"\n") {
			t.Errorf("tidak ada: %s", line)
		}
	}
}

func TestRunBerhentiSaatShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { NewMonitor("").Run(ctx); close(done) }()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("goroutine sampling tidak berhenti")
	}
}

func TestReadRuntime(t *testing.T) {
	if r := ReadRuntime(); r.Goroutines < 1 || r.HeapAllocMB <= 0 || r.SysMB < r.HeapAllocMB || math.IsNaN(r.SysMB) {
		t.Errorf("%+v", r)
	}
}

func TestRuntimeSamaDiSemuaService(t *testing.T) {
	mine, err := os.ReadFile("runtime.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"auth-service", "space-service", "booking-service"} {
		other, err := os.ReadFile(filepath.Join("..", "..", "..", s, "internal", "metrics", "runtime.go"))
		if err != nil || !bytes.Equal(mine, other) {
			t.Errorf("runtime.go di %s berbeda (%v)", s, err)
		}
	}
}
