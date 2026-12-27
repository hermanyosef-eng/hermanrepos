/** Isi GET /admin/metrics, dari services/api-gateway/internal/metrics. */
export type HealthStatus = "OK" | "DOWN" | "UNKNOWN";

export interface RuntimeStats {
  uptime_seconds: number;
  goroutines: number;
  heap_alloc_mb: number;
  sys_mb: number;
  gc_count: number;
}

export interface DbHealth {
  status: HealthStatus;
  ping_ms: number;
  open: number;
  in_use: number;
  idle: number;
  max: number;
}

export interface ServiceHealth {
  name: string;
  status: HealthStatus;
  runtime: RuntimeStats | null;
  db: DbHealth | null;
}

export interface EndpointStats {
  method: string;
  path: string;
  hits: number;
  client_errors: number;
  server_errors: number;
  avg_ms: number;
  p95_ms: number;
}

export interface MetricsPoint {
  at: string;
  rps: number;
  rps_4xx: number;
  rps_5xx: number;
  avg_ms: number | null;
  p95_ms: number | null;
  heap_mb: number;
  goroutines: number;
}

export interface Metrics {
  generated_at: string;
  uptime_seconds: number;
  window_seconds: number;
  http_summary: {
    total_requests: number;
    status_2xx: number;
    status_3xx: number;
    status_4xx: number;
    status_5xx: number;
    rps: number;
    error_rate_percent: number;
    client_error_rate_percent: number;
    avg_ms: number;
    p95_ms: number;
    p99_ms: number;
  };
  runtime: RuntimeStats;
  db_health: DbHealth;
  services: ServiceHealth[];
  top_endpoints: EndpointStats[];
  slowest_endpoints: EndpointStats[];
  failing_endpoints: EndpointStats[];
  timeseries: MetricsPoint[];
}
