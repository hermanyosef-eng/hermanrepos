package metrics

import (
	"context"
	"fmt"
	"io"
	"strings"
)

// ContentType adalah format teks Prometheus.
const ContentType = "text/plain; version=0.0.4; charset=utf-8"

var escape = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace

// WritePrometheus menulis metrik yang sama dalam format teks Prometheus.
func (m *Monitor) WritePrometheus(ctx context.Context, w io.Writer) {
	services, endpoints := m.services(ctx), m.Endpoints()
	head := func(name, kind, help string) { fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, kind) }

	m.mu.RLock()
	total, classes, sum, histogram := m.total, m.classes, m.sumMS, append([]uint64{}, m.histogram...)
	m.mu.RUnlock()

	head("lockinspace_http_requests_total", "counter", "Requests handled by the API gateway.")
	for class := 1; class < len(classes); class++ {
		fmt.Fprintf(w, "lockinspace_http_requests_total{class=\"%dxx\"} %d\n", class, classes[class])
	}
	head("lockinspace_http_request_duration_seconds", "histogram", "Request latency at the API gateway.")
	count := uint64(0)
	for i, le := range buckets {
		count += histogram[i]
		fmt.Fprintf(w, "lockinspace_http_request_duration_seconds_bucket{le=\"%g\"} %d\n", le/1000, count)
	}
	fmt.Fprintf(w, "lockinspace_http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", total)
	fmt.Fprintf(w, "lockinspace_http_request_duration_seconds_sum %g\nlockinspace_http_request_duration_seconds_count %d\n", sum/1000, total)

	head("lockinspace_endpoint_requests_total", "counter", "Requests per endpoint.")
	for _, e := range endpoints {
		fmt.Fprintf(w, "lockinspace_endpoint_requests_total{method=\"%s\",path=\"%s\"} %d\n", escape(e.Method), escape(e.Path), e.Hits)
	}
	head("lockinspace_endpoint_errors_total", "counter", "Failed requests per endpoint.")
	for _, e := range endpoints {
		labels := fmt.Sprintf(`method="%s",path="%s"`, escape(e.Method), escape(e.Path))
		fmt.Fprintf(w, "lockinspace_endpoint_errors_total{%s,class=\"4xx\"} %d\nlockinspace_endpoint_errors_total{%s,class=\"5xx\"} %d\n", labels, e.ClientErrors, labels, e.ServerErrors)
	}

	up := func(status string) int {
		if status == StatusOK {
			return 1
		}
		return 0
	}
	head("lockinspace_up", "gauge", "1 if the service answers.")
	for _, s := range services {
		fmt.Fprintf(w, "lockinspace_up{service=\"%s\"} %d\n", s.Name, up(s.Status))
	}
	for _, g := range []struct {
		name, kind, help string
		value            func(*Runtime) float64
	}{
		{"uptime_seconds", "gauge", "Seconds since the service started.", func(r *Runtime) float64 { return float64(r.UptimeSeconds) }},
		{"goroutines", "gauge", "Number of goroutines.", func(r *Runtime) float64 { return float64(r.Goroutines) }},
		{"heap_alloc_bytes", "gauge", "Allocated heap memory.", func(r *Runtime) float64 { return r.HeapAllocMB * bytesPerMB }},
		{"sys_bytes", "gauge", "Memory obtained from the OS.", func(r *Runtime) float64 { return r.SysMB * bytesPerMB }},
		{"gc_total", "counter", "Completed garbage collections.", func(r *Runtime) float64 { return float64(r.GCCount) }},
	} {
		head("lockinspace_"+g.name, g.kind, g.help)
		for _, s := range services {
			if s.Runtime != nil {
				fmt.Fprintf(w, "lockinspace_%s{service=\"%s\"} %.0f\n", g.name, s.Name, g.value(s.Runtime))
			}
		}
	}
	head("lockinspace_db_up", "gauge", "1 if the database answers.")
	for _, s := range services {
		if s.DB != nil {
			fmt.Fprintf(w, "lockinspace_db_up{service=\"%s\"} %d\n", s.Name, up(s.DB.Status))
		}
	}
	head("lockinspace_db_connections", "gauge", "Database pool connections.")
	for _, s := range services {
		if s.DB != nil {
			fmt.Fprintf(w, "lockinspace_db_connections{service=\"%[1]s\",state=\"in_use\"} %[2]d\nlockinspace_db_connections{service=\"%[1]s\",state=\"idle\"} %[3]d\n", s.Name, s.DB.InUse, s.DB.Idle)
		}
	}
}
