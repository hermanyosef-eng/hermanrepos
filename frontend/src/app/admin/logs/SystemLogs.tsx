"use client";

import { CalendarCheck, ChevronDown, CircleAlert, House, Info, LayoutGrid, LockKeyhole, RefreshCw, Router, TriangleAlert, UserLock, MessagesSquare } from "lucide-react";
import { useTranslations } from "next-intl";
import { useCallback, useEffect, useRef, useState } from "react";
import { FormError } from "@/components/FormError";
import { Pills } from "@/components/Pills";
import { SearchField } from "@/components/SearchField";
import { Toggle } from "@/components/Toggle";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";

/** Satu baris log. Field lain dari backend tetap ditampilkan di isi lengkapnya. */
export interface LogEntry {
  time: string;
  level: string;
  msg: string;
  service: string;
  request_id?: string;
  method?: string;
  path?: string;
  status?: number;
  latency_ms?: number;
  user_id?: string;
  ip?: string;
  error?: string;
  stack?: string;
}

const REFRESH_MS = 15_000;
const LEVELS = [
  { value: "ALL", icon: LayoutGrid },
  { value: "ERROR", icon: CircleAlert },
  { value: "WARN", icon: TriangleAlert },
  { value: "INFO", icon: Info },
] as const;
const SERVICES = [
  { value: "all", icon: LayoutGrid },
  { value: "api-gateway", icon: Router },
  { value: "auth-service", icon: UserLock },
  { value: "space-service", icon: House },
  { value: "booking-service", icon: CalendarCheck },
  { value: "inbox-service", icon: MessagesSquare },
] as const;
// Sengaja bukan merah, amber, atau biru, yang sudah berarti level.
const SERVICE_BADGE: Record<string, string> = {
  "auth-service": "badge-shape bg-violet-500/15 text-violet-800 dark:text-violet-300",
  "space-service": "badge-shape bg-teal-500/15 text-teal-800 dark:text-teal-300",
  "booking-service": "badge-shape bg-fuchsia-500/15 text-fuchsia-800 dark:text-fuchsia-300",
  "inbox-service": "badge-shape bg-indigo-500/15 text-indigo-800 dark:text-indigo-300",
};
const BADGE: Record<string, string> = { ERROR: "badge-danger", WARN: "badge-warning", INFO: "badge-info" };

export function SystemLogs() {
  const session = useAdminSession();
  return session && <Content />;
}

function Content() {
  const t = useTranslations();
  const [logs, setLogs] = useState<LogEntry[] | null>(null);
  const [service, setService] = useState("all");
  const [level, setLevel] = useState("ERROR");
  const [query, setQuery] = useState("");
  const [date, setDate] = useState("");
  const [auto, setAuto] = useState(false);
  const [busy, setBusy] = useState(false);
  const latest = useRef(0);

  const load = useCallback(async () => {
    const request = ++latest.current;
    const params = new URLSearchParams({ service, level, ...(query && { q: query }), ...(date && { date }) });
    const found = await api<LogEntry[]>(`/admin/logs?${params}`);
    // Jawaban filter lama yang datang terlambat tidak menimpa filter yang sedang dipilih.
    if (request === latest.current) setLogs(found);
  }, [service, level, query, date]);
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

  return (
    <div className="grid grid-cols-1 gap-5">
      <p className="flex items-start gap-2 text-sm text-zinc-600 dark:text-zinc-300">
        <LockKeyhole className="mt-0.5 size-4 shrink-0" strokeWidth={1.75} aria-hidden />
        {t("logs.readOnly")}
      </p>
      <section className="glass-panel grid grid-cols-1 gap-4 p-5 sm:p-6">
        <SearchField label={t("logs.search")} placeholder={t("logs.searchHint")} onSearch={setQuery} />
        <div className="min-w-0">
          <p className="text-sm font-semibold">{t("metrics.service")}</p>
          <Pills label={t("metrics.service")} items={SERVICES.map(({ value, icon }) => ({ value, label: value === "all" ? t("common.all") : value, icon }))} value={service} onChange={setService} />
        </div>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="max-w-full min-w-0">
            <p className="text-sm font-semibold">{t("logs.level")}</p>
            <Pills label={t("logs.level")} items={LEVELS.map(({ value, icon }) => ({ value, label: value === "ALL" ? t("common.all") : value, icon }))} value={level} onChange={setLevel} />
          </div>
          <div className="flex flex-wrap items-end gap-2">
            <label className="grid gap-1 text-sm font-semibold">
              {t("logs.date")}
              <input type="date" value={date} onChange={(e) => setDate(e.target.value)} className="glass-input min-h-11 w-44" />
            </label>
            {date && (
              <button type="button" className="btn-quiet min-h-11" onClick={() => setDate("")}>
                {t("logs.anyDate")}
              </button>
            )}
            <button type="button" className="btn min-h-11 gap-2" disabled={busy} onClick={() => void refresh()}>
              <RefreshCw className={`size-5 ${busy ? "motion-safe:animate-spin" : ""}`} strokeWidth={1.75} aria-hidden />
              {t("logs.refresh")}
            </button>
          </div>
        </div>
        <div className="flex items-center gap-3 text-sm">
          <Toggle label={t("logs.auto")} on={auto} onClick={() => setAuto(!auto)} />
          <span aria-hidden>{t("logs.auto")}</span>
        </div>
      </section>
      <FormError error={error} />
      {!logs && !error && <p role="status">{t("admin.loading")}</p>}
      {logs && (
        <section className="grid grid-cols-1 gap-3">
          <p role="status" className="text-sm text-zinc-600 tabular-nums dark:text-zinc-300">
            {t("logs.count", { count: logs.length })}
          </p>
          {logs.length === 0 ? (
            <div className="glass-panel grid gap-1 p-6 sm:p-8">
              <p className="font-semibold">{t("logs.empty")}</p>
              <p className="text-zinc-600 dark:text-zinc-300">{t("logs.emptyHint")}</p>
            </div>
          ) : (
            <ul className="glass-panel divide-y divide-zinc-900/10 overflow-hidden dark:divide-white/10">
              {logs.map((entry) => (
                <Row key={`${entry.time} ${entry.service} ${entry.request_id} ${entry.msg}`} entry={entry} />
              ))}
            </ul>
          )}
          {!date && <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("logs.scope")}</p>}
        </section>
      )}
    </div>
  );
}

function Row({ entry }: { entry: LogEntry }) {
  const t = useTranslations("logs");
  const f = useFormat();
  const [open, setOpen] = useState(false);
  const { stack, ...rest } = entry;
  const request = entry.path && [entry.method, entry.path, entry.status].filter(Boolean).join(" ");
  return (
    <li>
      <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="flex w-full items-start gap-3 p-4 text-start sm:px-6">
        <span className="grid min-w-0 flex-1 gap-1">
          <span className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-zinc-600 tabular-nums dark:text-zinc-300">
            <span className={BADGE[entry.level] ?? "badge"}>{entry.level}</span>
            <span className={SERVICE_BADGE[entry.service] ?? "badge"}>{entry.service}</span>
            <time dateTime={entry.time}>{f.logTime(entry.time)}</time>
          </span>
          {/* Isi log selalu kiri ke kanan, juga di bahasa Arab. */}
          <span dir="ltr" className="font-semibold wrap-anywhere rtl:text-right">
            {request || entry.msg}
          </span>
          {entry.error && (
            <span dir="ltr" className="line-clamp-2 text-sm wrap-anywhere text-zinc-600 rtl:text-right dark:text-zinc-300">
              {entry.error}
            </span>
          )}
        </span>
        <ChevronDown className={`mt-1 size-5 shrink-0 transition-transform duration-300 ${open ? "rotate-180" : ""}`} strokeWidth={1.75} aria-hidden />
      </button>
      {open && (
        <div className="grid grid-cols-1 gap-4 px-4 pb-5 sm:px-6">
          <Code title={t("detail")} text={JSON.stringify(rest, null, 2)} />
          {stack && <Code title={t("stack")} text={stack} />}
        </div>
      )}
    </li>
  );
}

function Code({ title, text }: { title: string; text: string }) {
  return (
    <figure className="grid min-w-0 gap-2">
      <figcaption className="text-sm font-semibold">{title}</figcaption>
      <pre dir="ltr" tabIndex={0} className="max-h-96 overflow-auto rounded-2xl bg-black/[0.04] p-4 text-left font-mono text-sm whitespace-pre-wrap wrap-anywhere dark:bg-white/[0.07]">
        {text}
      </pre>
    </figure>
  );
}
