"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { QrScanner } from "@/components/QrScanner";
import { toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { ScanResult } from "@/lib/types";

/** Pemindai tiket event di pintu masuk. Tertutup dulu supaya kamera tidak memenuhi halaman. */
export function TicketScanner({ scan }: { scan: (token: string) => Promise<ScanResult> }) {
  const t = useTranslations("ticketScan");
  const f = useFormat();
  const [open, setOpen] = useState(false);
  const [code, setCode] = useState("");
  const [result, setResult] = useState<ScanResult | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  async function verify(token: string) {
    setResult(null);
    setError(null);
    try {
      setResult(await scan(token));
      setCode("");
    } catch (err) {
      setError(toApiError(err));
    }
  }

  if (!open)
    return (
      <button type="button" className="btn min-h-11 justify-self-start px-6" onClick={() => setOpen(true)}>
        {t("open")}
      </button>
    );
  return (
    <section aria-label={t("open")} className="glass-panel grid gap-4 p-5">
      <QrScanner onScan={(token) => void verify(token)} />
      <form
        className="flex flex-wrap items-end gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          void verify(code);
        }}
      >
        <label className="field min-w-0 grow">
          {t("code")}
          <input value={code} onChange={(e) => setCode(e.target.value)} required maxLength={100} autoComplete="off" className="glass-input min-w-0" />
        </label>
        <button className="btn-quiet min-h-11 px-5">{t("check")}</button>
      </form>
      <FormError error={error} />
      {result && (
        <div role="status" className="grid gap-1">
          <p className="text-2xl font-semibold">{t(result.already_scanned ? "already" : "ok", { time: f.clockIn(result.timezone, result.scanned_at) })}</p>
          <p dir="auto" className="wrap-anywhere">
            {result.event_title} · {result.type_name}
          </p>
        </div>
      )}
    </section>
  );
}
