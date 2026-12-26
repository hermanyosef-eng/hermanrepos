"use client";

import { CircleCheckBig, History } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { QrScanner } from "@/components/QrScanner";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { CheckinResult } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

export function OwnerCheckin() {
  const t = useTranslations("checkin");
  const [code, setCode] = useState("");
  const [result, setResult] = useState<CheckinResult | null>(null);
  const { error, busy, run } = useSubmit(() => undefined);

  // Di HP hasilnya ada di bawah kamera, jadi layarnya digulir ke situ.
  const output = useRef<HTMLDivElement>(null);
  const answered = !busy && Boolean(error || result);
  useEffect(() => {
    if (answered) output.current?.scrollIntoView?.({ block: "nearest" });
  }, [answered]);

  const verify = (token: string) =>
    void run(async () => {
      setResult(null);
      setResult(await api<CheckinResult>("/owner/checkin/verify", { method: "POST", body: { token: token.trim().slice(0, 100) } }));
      setCode("");
      return "";
    });

  return (
    <div className="grid grid-cols-1 items-start gap-5 lg:grid-cols-2">
      <section className="glass-panel grid grid-cols-1 gap-5 p-6 sm:p-8">
        <p className="max-w-prose">{t("scanNote")}</p>
        <QrScanner onScan={verify} />
        <form
          className="grid grid-cols-1 gap-3 border-t border-zinc-900/10 pt-5 dark:border-white/10"
          onSubmit={(e) => {
            e.preventDefault();
            verify(code);
          }}
        >
          <label className="field">
            {t("codeLabel")}
            <input
              required
              dir="ltr"
              autoComplete="off"
              autoCapitalize="none"
              spellCheck={false}
              maxLength={100}
              value={code}
              onChange={(e) => setCode(e.target.value)}
              className="glass-input font-mono"
            />
          </label>
          <button className="btn-quiet min-h-11 justify-self-start px-6" disabled={busy || !code.trim()}>
            {t("verify")}
          </button>
        </form>
      </section>
      <div ref={output} aria-live="polite" className="grid scroll-my-6 grid-cols-1 gap-4">
        {busy && <p>{t("verifying")}</p>}
        <FormError error={error} />
        {!error && !busy && (result ? <ResultCard result={result} /> : <p className="glass-panel p-6 sm:p-8">{t("waiting")}</p>)}
      </div>
    </div>
  );
}

function ResultCard({ result: r }: { result: CheckinResult }) {
  const t = useTranslations("checkin");
  const common = useTranslations("common");
  const f = useFormat();
  const Icon = r.already_checked_in ? History : CircleCheckBig;
  return (
    <section className="glass-panel grid grid-cols-1 gap-5 p-6 transition-all duration-300 sm:p-8 starting:translate-y-2 starting:opacity-0">
      <div className="flex items-start gap-3">
        <Icon className={`mt-0.5 size-8 shrink-0 ${r.already_checked_in ? "text-amber-700 dark:text-amber-300" : "text-emerald-700 dark:text-emerald-300"}`} strokeWidth={1.75} aria-hidden />
        <div>
          <h2>{t(r.already_checked_in ? "already" : "success")}</h2>
          {r.checked_in_at && (
            <p>
              {t.rich(r.already_checked_in ? "alreadyAt" : "arrived", { time: () => <bdi>{f.localTime(r.checked_in_at!, r.timezone)}</bdi> })}
            </p>
          )}
        </div>
      </div>
      <dl className="grid grid-cols-[auto_1fr] gap-x-5 gap-y-2">
        <dt className="text-zinc-600 dark:text-zinc-300">{t("customer")}</dt>
        <dd dir="auto" className="font-semibold wrap-anywhere">{r.customer_name || t("unknownCustomer")}</dd>
        <dt className="text-zinc-600 dark:text-zinc-300">{t("room")}</dt>
        <dd dir="auto" className="font-semibold">{r.space_title}</dd>
        <dt className="text-zinc-600 dark:text-zinc-300">{t("schedule")}</dt>
        <dd>
          <bdi>{f.localTime(r.start_time, r.timezone)}</bdi>
        </dd>
        <dt className="text-zinc-600 dark:text-zinc-300">{t("duration")}</dt>
        <dd>{common("hours", { count: r.duration_hours })}</dd>
        {r.invoice_number && (
          <>
            <dt className="text-zinc-600 dark:text-zinc-300">{t("invoice")}</dt>
            <dd>
              <bdi>{r.invoice_number}</bdi>
            </dd>
          </>
        )}
      </dl>
    </section>
  );
}
