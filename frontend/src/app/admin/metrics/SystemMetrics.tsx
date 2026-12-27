"use client";

import { Pause, Play, RefreshCw } from "lucide-react";
import { useTranslations } from "next-intl";
import { useCallback, useEffect, useState } from "react";
import { ChartCard, type ChartProps } from "@/components/charts/ChartCard";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { EndpointTable, ServiceTable } from "./tables";
import type { Metrics, MetricsPoint } from "./types";

const REFRESH_MS = 10_000;
const MAIN = "var(--brand)";
const MUTED = "var(--chart-muted)";
const DANGER = "var(--chart-cancelled)";

export function SystemMetrics() {
  const session = useAdminSession();
  return session && <Content />;
}

function Content() {
  const t = useTranslations("metrics");
  const common = useTranslations("admin");
  const f = useFormat();
  const [data, setData] = useState<Metrics | null>(null);
  const [auto, setAuto] = useState(true);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => setData(await api<Metrics>("/admin/metrics")), []);
  const { error, run } = useAdminActions(load);

  useEffect(() => {
    if (!auto) return;
    const timer = setInterval(() => {
      if (!document.hidden) void run();
    }, REFRESH_MS);
    return () => clearInterval(timer);
  }, [auto, run]);

  async function refresh() {
    setBusy(true);
    await run();
    setBusy(false);
  }

  if (!data) return error ? <FormError error={error} /> : <p role="status">{common("loading")}</p>;

  const { http_summary: http, runtime, db_health: db } = data;
  const rows = (pick: (p: MetricsPoint) => ChartProps["rows"][number]["values"]) => data.timeseries.map((p) => ({ label: f.clock(p.at), title: f.logTime(p.at), values: pick(p) }));
  const chart = { by: t("time"), empty: t(data.timeseries.length ? "noTraffic" : "noSamples") };
  return (
    <div className="grid grid-cols-1 gap-5 xl:grid-cols-2">
      <div className="flex flex-wrap items-center justify-between gap-3 xl:col-span-2">
        <p className="text-sm text-zinc-600 tabular-nums dark:text-zinc-300">{t(auto ? "updatedAuto" : "updated", { time: f.logTime(data.generated_at) })}</p>
        <div className="flex flex-wrap gap-2">
          <button type="button" className="btn-quiet min-h-11 gap-2" onClick={() => setAuto(!auto)}>
            {auto ? <Pause className="size-5" strokeWidth={1.75} aria-hidden /> : <Play className="size-5" strokeWidth={1.75} aria-hidden />}
            {t(auto ? "pause" : "resume")}
          </button>
          <button type="button" className="btn min-h-11 gap-2" disabled={busy} onClick={() => void refresh()}>
            <RefreshCw className={`size-5 ${busy ? "motion-safe:animate-spin" : ""}`} strokeWidth={1.75} aria-hidden />
            {t("refreshNow")}
          </button>
        </div>
      </div>
      {error && (
        <div className="xl:col-span-2">
          <FormError error={error} />
        </div>
      )}
      <dl className="grid grid-cols-1 gap-5 sm:grid-cols-2 xl:col-span-2 2xl:grid-cols-4">
        <Kpi label={t("uptime")} value={f.duration(data.uptime_seconds)} note={t("dbStatus", { status: t(`status${db.status}`), ping: f.milliseconds(db.ping_ms) })} alert={db.status !== "OK"} />
        <Kpi
          label={t("requests")}
          value={f.number(http.rps)}
          note={t("errorRates", { server: f.percent(http.error_rate_percent), client: f.percent(http.client_error_rate_percent) })}
          alert={http.error_rate_percent > 0}
        />
        <Kpi label={t("latency")} value={f.milliseconds(http.p95_ms)} note={t("latencyNote", { avg: f.milliseconds(http.avg_ms), p99: f.milliseconds(http.p99_ms) })} />
        <Kpi label={t("memory")} value={f.megabytes(runtime.heap_alloc_mb)} note={t("memoryNote", { goroutines: f.number(runtime.goroutines), sys: f.megabytes(runtime.sys_mb) })} />
      </dl>
      <p className="text-sm text-zinc-600 xl:col-span-2 dark:text-zinc-300">{t("window")}</p>

      <ChartCard
        {...chart}
        kind="line"
        title={t("traffic")}
        note={t("trafficNote")}
        rows={rows((p) => ({ rps: p.rps, client: p.rps_4xx, server: p.rps_5xx }))}
        series={[
          { key: "rps", label: t("rps"), color: MAIN },
          { key: "client", label: t("errors4xx"), color: MUTED },
          { key: "server", label: t("errors5xx"), color: DANGER },
        ]}
        format={f.number}
      />
      <ChartCard
        {...chart}
        kind="line"
        title={t("latencyChart")}
        note={t("latencyChartNote")}
        rows={rows((p) => ({ p95: p.p95_ms, avg: p.avg_ms }))}
        series={[
          { key: "p95", label: "P95", color: MAIN },
          { key: "avg", label: t("avg"), color: MUTED },
        ]}
        format={f.milliseconds}
        axis={f.compact}
      />
      {/* Satuannya berbeda, jadi dua grafik; dua sumbu di satu grafik mudah salah dibaca. */}
      <ChartCard {...chart} kind="area" title={t("heap")} note={t("heapNote")} rows={rows((p) => ({ heap: p.heap_mb }))} series={[{ key: "heap", label: t("heap"), color: MAIN }]} format={f.megabytes} axis={f.compact} />
      <ChartCard {...chart} kind="area" title={t("goroutines")} note={t("goroutinesNote")} rows={rows((p) => ({ goroutines: p.goroutines }))} series={[{ key: "goroutines", label: t("goroutines"), color: MAIN }]} format={f.number} />

      <EndpointTable data={data} />
      <ServiceTable services={data.services} />
    </div>
  );
}

function Kpi({ label, value, note, alert = false }: { label: string; value: string; note: string; alert?: boolean }) {
  return (
    <div className="glass-panel flex flex-col gap-1 p-6">
      <dt className="text-sm text-zinc-600 dark:text-zinc-300">{label}</dt>
      <dd className="text-3xl font-semibold tabular-nums">{value}</dd>
      <dd className={`text-sm tabular-nums ${alert ? "font-semibold text-rose-700 dark:text-rose-300" : "text-zinc-600 dark:text-zinc-300"}`}>{note}</dd>
    </div>
  );
}
