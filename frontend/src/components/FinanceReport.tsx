"use client";

import { Download } from "lucide-react";
import { useCallback, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { Stats, TABLE } from "@/app/owner/dashboard/Stats";
import { FormError } from "@/components/FormError";
import { useRegionConfig } from "@/components/RegionConfig";
import { api } from "@/lib/api";
import { download } from "@/lib/download";
import { useFormat } from "@/lib/format";
import { PAYOUT_BADGE } from "@/lib/status";
import type { FinanceReport as Report } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useSubmit } from "@/lib/useSubmit";
import { TierCard } from "./TierCard";

const YEARS = 5;
const NOTHING = { transactions: 0, subtotal_amount: 0, addon_amount: 0, platform_discount: 0, owner_discount: 0, admin_fee_amount: 0, tax_amount: 0, commission_amount: 0, cancel_penalty_amount: 0, owner_net_amount: 0, refunds: 0, refunded_amount: 0 };

/** Laporan keuangan dan pajak satu bulan, dengan unduhan CSV dan PDF. Admin melihat semua space, owner hanya miliknya. */
export function FinanceReport({ role }: { role: "admin" | "owner" }) {
  const t = useTranslations("reports");
  const f = useFormat();
  const locale = useLocale();
  const { currency: home } = useRegionConfig();
  const [{ year, month }, setPeriod] = useState(() => ({ year: new Date().getFullYear(), month: new Date().getMonth() + 1 }));
  const [data, setData] = useState<Report | null>(null);
  const path = `/${role}/reports/finance?month=${month}&year=${year}`;
  const load = useCallback(async () => setData(await api<Report>(path)), [path]);
  const { error } = useAdminActions(load);
  const file = useSubmit(() => undefined);
  const admin = role === "admin";
  // Balasan untuk bulan yang sudah ditinggalkan tidak ditampilkan.
  const report = data?.year === year && data.month === month ? data : null;

  const save = (format: "csv" | "pdf") =>
    void file.run(async () => {
      await download(`${path}&format=${format}&lang=${locale}`, `lockinspace-tax-report-${year}-${String(month).padStart(2, "0")}.${format}`);
      return "";
    });
  const thisYear = new Date().getFullYear();
  const count = report?.totals.reduce((n, x) => n + x.transactions + x.refunds, 0) ?? 0;

  return (
    <div className="grid grid-cols-1 gap-5">
      {data?.tiers?.map((tier) => <TierCard key={tier.currency} tier={tier} />)}
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="flex gap-3">
          <label className="field">
            {t("month")}
            <select value={month} onChange={(e) => setPeriod({ year, month: Number(e.target.value) })} className="glass-input">
              {Array.from({ length: 12 }, (_, i) => (
                <option key={i} value={i + 1}>
                  {f.monthName(i + 1)}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            {t("year")}
            <select value={year} onChange={(e) => setPeriod({ year: Number(e.target.value), month })} className="glass-input">
              {Array.from({ length: YEARS }, (_, i) => (
                <option key={i}>{thisYear - i}</option>
              ))}
            </select>
          </label>
        </div>
        <div role="group" aria-label={t("download")} className="flex flex-wrap items-center gap-2">
          <span className="w-full font-semibold sm:w-auto">{t("download")}</span>
          {(["csv", "pdf"] as const).map((format) => (
            <button key={format} type="button" className="btn-quiet min-h-11 gap-2" disabled={file.busy} onClick={() => save(format)}>
              <Download className="size-4.5" strokeWidth={1.75} aria-hidden />
              {format.toUpperCase()}
            </button>
          ))}
        </div>
      </div>
      <FormError error={error ?? file.error} />
      {!report && !error && <p role="status">{t("loading")}</p>}
      {report && (
        <>
          {(report.totals.length > 0 ? report.totals : [{ ...NOTHING, currency: home }]).map((x) => {
            const money = (n: number) => f.money(n, x.currency);
            return (
              <Stats
                key={x.currency}
                items={[
                  { label: t(admin ? "gmv" : "gross"), value: money(x.subtotal_amount), note: t("bookingCount", { count: x.transactions }) },
                  ...(x.addon_amount > 0 ? [{ label: t("addons"), value: money(x.addon_amount) }] : []),
                  ...(admin
                    ? [
                        { label: t("subsidy"), value: money(x.platform_discount) },
                        { label: t("commissionIncome"), value: money(x.commission_amount) },
                        { label: t("adminFees"), value: money(x.admin_fee_amount) },
                      ]
                    : [
                        { label: t("ownerDiscount"), value: money(x.owner_discount) },
                        { label: t("commission"), value: money(x.commission_amount) },
                        {
                          label: t("net"),
                          value: money(x.owner_net_amount),
                          note: x.cancel_penalty_amount > 0 ? t("penaltyIncluded", { amount: money(x.cancel_penalty_amount) }) : undefined,
                        },
                      ]),
                  { label: t(admin ? "taxTotal" : "taxEstimate"), value: money(x.tax_amount) },
                ]}
              />
            );
          })}
          {report.totals.map(
            (x) => x.refunds > 0 && <p key={x.currency}>{t("refundNote", { count: x.refunds, amount: f.money(x.refunded_amount, x.currency) })}</p>,
          )}
          {report.transactions.length === 0 ? (
            <p className="glass-panel p-6">{t("empty")}</p>
          ) : (
            <Rows rows={report.transactions} admin={admin} />
          )}
          {count > report.transactions.length && <p>{t("partial", { shown: report.transactions.length, total: count })}</p>}
          {!!report.tickets?.length && <TicketSales rows={report.tickets} />}
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("note")}</p>
        </>
      )}
    </div>
  );
}

/** Pendapatan platform dari tiket event, terpisah dari booking karena tidak memakai invoice. */
function TicketSales({ rows }: { rows: NonNullable<Report["tickets"]> }) {
  const t = useTranslations("reports");
  const f = useFormat();
  return (
    <section aria-label={t("ticketSales")} className="grid gap-2">
      <h2 className="text-lg font-semibold">{t("ticketSales")}</h2>
      <div className="glass-panel overflow-x-auto p-3" tabIndex={0}>
        <table className={TABLE}>
          <thead>
            <tr>
              {[t("event"), t("ticketCount"), t("ticketGross"), t("commissionIncome"), t("organizerShare")].map((c) => (
                <th key={c} scope="col">
                  {c}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((r, i) => (
              <tr key={i}>
                <td dir="auto">{r.event_title}</td>
                <td>{f.number(r.tickets)}</td>
                <td>{f.money(r.gross_amount, r.currency)}</td>
                <td>{f.money(r.commission_amount, r.currency)}</td>
                <td>{f.money(r.organizer_net_amount, r.currency)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

function Rows({ rows, admin }: { rows: Report["transactions"]; admin: boolean }) {
  const t = useTranslations("reports");
  const owner = useTranslations("owner");
  const f = useFormat();
  const columns = [t("subtotal"), t("addons"), admin && t("subsidy"), t("ownerDiscount"), t("commission"), t("penalty"), admin ? t("adminFee") : t("net"), t("tax"), admin && t("paid")];
  return (
    <div className="glass-panel overflow-x-auto p-3" tabIndex={0} role="region" aria-label={t("transactions")}>
      <table className={TABLE}>
        <thead>
          <tr>
            <th scope="col">{t("invoice")}</th>
            <th scope="col">{t("space")}</th>
            {columns.map(
              (c) =>
                c && (
                  <th key={c} scope="col" className="text-end">
                    {c}
                  </th>
                ),
            )}
            <th scope="col">{t("status")}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((x) => {
            const amounts = [
              x.subtotal_amount,
              x.addon_amount,
              admin && x.platform_discount,
              x.owner_discount,
              x.commission_amount,
              x.cancel_penalty_amount,
              admin ? x.admin_fee_amount : x.owner_net_amount,
              x.tax_amount,
              admin && x.total_paid_amount,
            ];
            return (
              <tr key={x.booking_id}>
                <td className="whitespace-nowrap">
                  <bdi className="block font-semibold">{x.invoice_number}</bdi>
                  <span className="text-sm text-zinc-500 dark:text-zinc-400">{f.articleDate(x.paid_at, x.timezone)}</span>
                </td>
                <td className="min-w-36">{x.space_title}</td>
                {amounts.map(
                  (n, i) =>
                    n !== false && (
                      <td key={i} className="text-end whitespace-nowrap tabular-nums">
                        {f.money(n, x.currency)}
                        {i === 4 && <span className="block text-sm text-zinc-500 dark:text-zinc-400">{f.percent(x.commission_rate)}</span>}
                      </td>
                    ),
                )}
                <td>
                  <span className={PAYOUT_BADGE[x.payout_status]}>{owner(`payout${x.payout_status}`)}</span>
                  {x.cancelled && <span className="mt-1 block text-sm whitespace-nowrap">{t("cancelled")}</span>}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
