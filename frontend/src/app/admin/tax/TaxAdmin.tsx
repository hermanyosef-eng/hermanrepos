"use client";

import { useConfirm } from "@/lib/useConfirm";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, toApiError, type ApiError } from "@/lib/api";
import { download } from "@/lib/download";
import { useFormat } from "@/lib/format";
import { isSuperadmin } from "@/lib/roles";
import type { TaxLedger } from "@/lib/types";
import { useAdminSession } from "@/lib/useAdminSession";

export function TaxAdmin() {
  const session = useAdminSession();
  return session && <Ledger superadmin={isSuperadmin(session.user.role)} />;
}

function Ledger({ superadmin }: { superadmin: boolean }) {
  const t = useTranslations("tax");
  const locale = useLocale();
  const f = useFormat();
  const [data, setData] = useState<TaxLedger | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const { ask, dialog } = useConfirm();

  const load = useCallback(async () => setData(await api<TaxLedger>("/admin/tax")), []);
  useEffect(() => {
    load().catch((err: unknown) => setError(toApiError(err)));
  }, [load]);

  async function run(work: () => Promise<unknown>) {
    setBusy(true);
    setError(null);
    try {
      await work();
      await load();
      return true;
    } catch (err) {
      setError(toApiError(err));
      return false;
    } finally {
      setBusy(false);
    }
  }

  async function record(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const target = e.currentTarget;
    const form = new FormData(target);
    const body = { currency: form.get("currency"), period: form.get("period"), amount: Number(form.get("amount")), paid_on: form.get("paid_on"), reference: form.get("reference") };
    if (await run(() => api("/admin/tax/remittances", { method: "POST", body }))) target.reset();
  }

  if (!data) return <FormError error={error} />;
  const totals = [
    ["collected", t("collected")],
    ["returned", t("returned")],
    ["remitted", t("remitted")],
  ] as const;

  return (
    <div className="grid gap-4">
      <p>{t("intro")}</p>
      {dialog}
      <FormError error={error} />
      <label className="glass-panel flex items-start gap-3 p-6">
        <input
          type="checkbox"
          role="switch"
          className="mt-0.5 size-5"
          checked={data.ppn_enabled}
          disabled={!superadmin || busy}
          onChange={(e) => void run(() => api("/admin/tax/ppn", { method: "PUT", body: { enabled: e.target.checked } }))}
        />
        <span className="min-w-0">
          <span className="block font-semibold">{t("ppn")}</span>
          <span className="block text-sm">{t(superadmin ? "ppnHint" : "ppnLocked")}</span>
        </span>
      </label>
      {data.balances.length === 0 && <p className="glass-panel p-6">{t("empty")}</p>}
      <div className="grid gap-4 md:grid-cols-2">
        {data.balances.map((b) => (
          <section key={b.currency} className="glass-panel grid gap-2 p-6" aria-label={`${t("outstanding")} ${b.currency}`}>
            <p className="field-label">
              {t("outstanding")} · {b.currency}
            </p>
            <p className="text-3xl font-bold tabular-nums" dir="ltr">
              {f.money(b.outstanding, b.currency)}
            </p>
            <dl className="grid gap-1 text-sm">
              {totals.map(([key, label]) => (
                <div key={key} className="flex justify-between gap-4">
                  <dt>{label}</dt>
                  <dd className="tabular-nums" dir="ltr">
                    {f.money(b[key], b.currency)}
                  </dd>
                </div>
              ))}
            </dl>
          </section>
        ))}
      </div>

      {data.periods.length > 0 && (
        <section className="glass-panel p-6" aria-labelledby="periods">
          <h2 id="periods" className="mb-3 text-lg font-semibold">
            {t("periods")}
          </h2>
          <ul className="grid gap-3">
            {data.periods.map((p) => (
              <li key={p.period + p.currency} className="flex flex-wrap items-center justify-between gap-2 border-b border-zinc-900/10 pb-3 last:border-0 last:pb-0 dark:border-white/10">
                <p className="min-w-0 wrap-anywhere">
                  <span className="block font-semibold">
                    {f.monthName(Number(p.period.slice(5)))} {p.period.slice(0, 4)} · {p.currency}
                  </span>
                  <span className="block text-sm">{totals.map(([key, label]) => `${label} ${f.money(p[key], p.currency)}`).join(" · ")}</span>
                </p>
                <button
                  type="button"
                  className="btn-quiet min-h-11 px-5"
                  aria-label={t("downloadPeriod", { period: p.period })}
                  onClick={() => void run(() => download(`/admin/tax/export?month=${p.period}&lang=${locale}`, `lockinspace-tax-${p.period}.csv`))}
                >
                  CSV
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}

      <section className="glass-panel grid gap-4 p-6" aria-labelledby="remit">
        <h2 id="remit" className="text-lg font-semibold">
          {t("record")}
        </h2>
        <form onSubmit={(e) => void record(e)} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
          <label className="field">
            {t("currency")}
            <select name="currency" className="glass-input">
              {data.balances.map((b) => (
                <option key={b.currency}>{b.currency}</option>
              ))}
            </select>
          </label>
          <label className="field">
            {t("period")}
            <input name="period" type="month" required className="glass-input min-w-0" />
          </label>
          <label className="field">
            {t("amount")}
            <input name="amount" type="number" required min={1} className="glass-input min-w-0" />
          </label>
          <label className="field">
            {t("paidOn")}
            <input name="paid_on" type="date" required className="glass-input min-w-0" />
          </label>
          <label className="field">
            {t("reference")}
            <input name="reference" required minLength={3} maxLength={80} className="glass-input min-w-0" />
          </label>
          <button className="btn sm:col-span-2 lg:col-span-5 lg:justify-self-start" disabled={busy || data.balances.length === 0}>
            {t("save")}
          </button>
        </form>
        <ul className="grid gap-2">
          {data.remittances.map((r) => (
            <li key={r.id} className="flex flex-wrap items-center justify-between gap-2">
              <p className="min-w-0 wrap-anywhere">
                <span className="block font-semibold" dir="ltr">
                  {f.money(r.amount, r.currency)} · {r.reference}
                </span>
                <span className="block text-sm">{t("remittedOn", { period: r.period, date: f.mediumDate(r.paid_on) })}</span>
              </p>
              {superadmin && (
                <button type="button" className="btn-quiet min-h-11 px-5" disabled={busy} onClick={() => ask(t("void"), () => run(() => api(`/admin/tax/remittances/${r.id}`, { method: "DELETE" })))}>
                  {t("void")}
                </button>
              )}
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}
