import { CircleAlert, ListOrdered, Timer } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { TABLE } from "@/app/owner/dashboard/Stats";
import { Pills } from "@/components/Pills";
import { useFormat } from "@/lib/format";
import type { HealthStatus, Metrics, ServiceHealth } from "./types";

const PANEL = "glass-panel grid min-w-0 grid-cols-1 content-start gap-4 p-6 sm:p-8 xl:col-span-2";
const NOTE = "text-sm text-zinc-600 dark:text-zinc-300";
const BADGE: Record<HealthStatus, string> = { OK: "badge-success", DOWN: "badge-danger", UNKNOWN: "badge-warning" };
const SORTS = [
  { value: "top_endpoints", label: "sortHits", icon: ListOrdered },
  { value: "slowest_endpoints", label: "sortSlow", icon: Timer },
  { value: "failing_endpoints", label: "sortErrors", icon: CircleAlert },
] as const;

export function EndpointTable({ data }: { data: Metrics }) {
  const t = useTranslations("metrics");
  const f = useFormat();
  const [sort, setSort] = useState<(typeof SORTS)[number]["value"]>("top_endpoints");
  const list = data[sort];
  return (
    <section aria-label={t("endpoints")} className={PANEL}>
      <div>
        <h2>{t("endpoints")}</h2>
        <p className={NOTE}>{t("endpointsNote")}</p>
      </div>
      <Pills label={t("endpoints")} items={SORTS.map((s) => ({ ...s, label: t(s.label) }))} value={sort} onChange={(v) => setSort(SORTS.find((s) => s.value === v)?.value ?? "top_endpoints")} />
      {list.length === 0 ? (
        <p>{t(sort === "failing_endpoints" ? "noErrors" : "noEndpoints")}</p>
      ) : (
        <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={t("endpoints")}>
          <table className={`${TABLE} text-sm`}>
            <thead>
              <tr>
                <th scope="col">{t("method")}</th>
                <th scope="col">{t("path")}</th>
                {[t("hits"), "4xx", "5xx", t("avg"), "P95"].map((h) => (
                  <th key={h} scope="col" className="text-end">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {list.map((e) => (
                <tr key={`${e.method} ${e.path}`}>
                  <td className="font-semibold">{e.method === "*" ? "" : e.method}</td>
                  <td className="min-w-56 wrap-anywhere">{e.path === "*" ? t("other") : <bdi dir="ltr">{e.path}</bdi>}</td>
                  <td className="text-end tabular-nums">{f.number(e.hits)}</td>
                  <td className="text-end tabular-nums">{f.number(e.client_errors)}</td>
                  <td className={`text-end tabular-nums ${e.server_errors ? "font-semibold text-rose-700 dark:text-rose-300" : ""}`}>{f.number(e.server_errors)}</td>
                  <td className="text-end whitespace-nowrap tabular-nums">{f.milliseconds(e.avg_ms)}</td>
                  <td className="text-end whitespace-nowrap tabular-nums">{f.milliseconds(e.p95_ms)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}

export function ServiceTable({ services }: { services: ServiceHealth[] }) {
  const t = useTranslations("metrics");
  const f = useFormat();
  return (
    <section aria-label={t("services")} className={PANEL}>
      <div>
        <h2>{t("services")}</h2>
        <p className={NOTE}>{t("servicesNote")}</p>
      </div>
      <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={t("services")}>
        <table className={`${TABLE} text-sm`}>
          <thead>
            <tr>
              <th scope="col">{t("service")}</th>
              <th scope="col">{t("status")}</th>
              {[t("uptime"), t("heap"), t("goroutines"), t("gc"), t("ping"), t("connections")].map((h) => (
                <th key={h} scope="col" className="text-end">
                  {h}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {services.map(({ name, status, runtime: r, db }) => {
              // Service bisa hidup sementara database-nya mati; yang ditampilkan adalah yang bermasalah.
              const shown = status === "OK" && db ? db.status : status;
              const dbUp = db && db.status !== "UNKNOWN" ? db : null;
              const cells = [
                r && f.duration(r.uptime_seconds),
                r && f.megabytes(r.heap_alloc_mb),
                r && f.number(r.goroutines),
                r && f.number(r.gc_count),
                dbUp && f.milliseconds(dbUp.ping_ms),
                dbUp && t("connectionsOf", { used: dbUp.in_use, idle: dbUp.idle, max: dbUp.max }),
              ];
              return (
                <tr key={name}>
                  <td className="font-semibold whitespace-nowrap">{name}</td>
                  <td>
                    <span className={BADGE[shown]}>{shown === status ? t(`status${status}`) : t("dbOnly", { status: t(`status${shown}`) })}</span>
                  </td>
                  {cells.map((cell, i) => (
                    <td key={i} className="text-end whitespace-nowrap tabular-nums">
                      {cell ?? "–"}
                    </td>
                  ))}
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </section>
  );
}
