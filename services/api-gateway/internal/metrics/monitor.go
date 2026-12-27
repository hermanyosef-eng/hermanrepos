package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	fetchTimeout = 2 * time.Second
	maxReport    = 64 << 10
)

// Target adalah service yang ditanyai lewat GET /internal/metrics.
type Target struct{ Name, URL string }

// Monitor menggabungkan metrik HTTP gateway dengan kondisi semua service.
type Monitor struct {
	*Collector
	targets []Target
	token   string
	client  *http.Client
}

func NewMonitor(token string, targets ...Target) *Monitor {
	return &Monitor{NewCollector(), targets, token, &http.Client{Timeout: fetchTimeout}}
}

type Service struct {
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Runtime *Runtime `json:"runtime"`
	DB      *DB      `json:"db"`
}

// Overview adalah isi GET /api/v1/admin/metrics.
type Overview struct {
	GeneratedAt      time.Time   `json:"generated_at"`
	UptimeSeconds    int64       `json:"uptime_seconds"`
	WindowSeconds    int         `json:"window_seconds"`
	HTTP             HTTPSummary `json:"http_summary"`
	Runtime          Runtime     `json:"runtime"` // jumlah semua service, kecuali uptime
	DB               DB          `json:"db_health"`
	Services         []Service   `json:"services"`
	TopEndpoints     []Endpoint  `json:"top_endpoints"`
	SlowestEndpoints []Endpoint  `json:"slowest_endpoints"`
	FailingEndpoints []Endpoint  `json:"failing_endpoints"`
	Timeseries       []Point     `json:"timeseries"`
}

// Run mengambil satu titik grafik setiap SampleEvery sampai ctx dibatalkan.
func (m *Monitor) Run(ctx context.Context) {
	ticker := time.NewTicker(SampleEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sum, _ := combine(m.services(ctx))
			if ctx.Err() == nil {
				m.Sample(sum.HeapAllocMB, sum.Goroutines)
			}
		}
	}
}

func (m *Monitor) Overview(ctx context.Context) Overview {
	services := m.services(ctx)
	runtime, db := combine(services)
	endpoints := m.Endpoints()
	failing := slices.DeleteFunc(slices.Clone(endpoints), func(e Endpoint) bool { return e.ClientErrors+e.ServerErrors == 0 })
	top := func(list []Endpoint) []Endpoint { return list[:min(len(list), topEndpoints)] }
	return Overview{
		GeneratedAt: m.now().UTC(), UptimeSeconds: runtime.UptimeSeconds, WindowSeconds: int(Window.Seconds()),
		HTTP: m.Summary(), Runtime: runtime, DB: db, Services: services,
		TopEndpoints:     top(endpoints),
		SlowestEndpoints: top(sorted(endpoints, func(e Endpoint) float64 { return e.P95MS })),
		// 5xx selalu di atas 4xx, karena 4xx biasanya kesalahan pengirim.
		FailingEndpoints: top(sorted(failing, func(e Endpoint) float64 { return float64(e.ServerErrors)*1e9 + float64(e.ClientErrors) })),
		Timeseries:       m.Points(),
	}
}

// services menanyai semua service bersamaan; gateway sendiri di urutan pertama.
func (m *Monitor) services(ctx context.Context) []Service {
	own := ReadRuntime()
	out := make([]Service, len(m.targets)+1)
	out[0] = Service{Name: "api-gateway", Status: StatusOK, Runtime: &own}
	var wg sync.WaitGroup
	for i, t := range m.targets {
		wg.Go(func() {
			s := Service{Name: t.Name, Status: StatusDown, DB: &DB{Status: StatusUnknown}}
			if r, err := m.fetch(ctx, t.URL); err == nil {
				s = Service{t.Name, StatusOK, &r.Runtime, r.DB}
			}
			out[i+1] = s
		})
	}
	wg.Wait()
	return out
}

func (m *Monitor) fetch(ctx context.Context, url string) (Report, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(url, "/")+"/internal/metrics", nil)
	if err != nil {
		return Report{}, err
	}
	req.Header.Set("X-Internal-Token", m.token)
	res, err := m.client.Do(req)
	if err != nil {
		return Report{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Report{}, fmt.Errorf("service membalas %s", res.Status)
	}
	var body struct{ Data Report }
	err = json.NewDecoder(http.MaxBytesReader(nil, res.Body, maxReport)).Decode(&body)
	return body.Data, err
}

func combine(services []Service) (sum Runtime, db DB) {
	db.Status = StatusOK
	for _, s := range services {
		if r := s.Runtime; r != nil {
			if s.Name == "api-gateway" {
				sum.UptimeSeconds = r.UptimeSeconds
			}
			sum.Goroutines += r.Goroutines
			sum.HeapAllocMB += r.HeapAllocMB
			sum.SysMB += r.SysMB
			sum.GCCount += r.GCCount
		}
		if d := s.DB; d != nil {
			if d.Status == StatusDown || d.Status == StatusUnknown && db.Status == StatusOK {
				db.Status = d.Status
			}
			db.PingMS = max(db.PingMS, d.PingMS) // yang paling lambat
			db.Open += d.Open
			db.InUse += d.InUse
			db.Idle += d.Idle
			db.Max += d.Max
		}
	}
	sum.HeapAllocMB, sum.SysMB = round(sum.HeapAllocMB), round(sum.SysMB)
	return sum, db
}
