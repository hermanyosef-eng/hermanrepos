"use client";

import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { MyBooking, Settlement } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

interface Props {
  booking: MyBooking;
  quote: Settlement;
  onClose: () => void;
  onDone: (message: string) => void;
  /** Dipanggil saat rinciannya tidak berlaku lagi, supaya daftar dan modal ini memuat angka baru. */
  onStale: () => void;
}

/** Rincian uang sebelum booking dibatalkan. Angkanya dari backend, dan hanya angka yang tampil ini yang disetujui. */
export function CancelModal({ booking: b, quote: q, onClose, onDone, onStale }: Props) {
  const t = useTranslations("cancellation");
  const f = useFormat();
  const { error, busy, run } = useSubmit(onDone);
  const money = (n: number) => f.money(n, b.currency);

  const submit = () =>
    void run(async () => {
      try {
        const done = await api<Settlement>(`/bookings/${b.id}/cancel`, { method: "POST", body: { refund_amount: q.refund_amount } });
        return t("done", { space: b.space_title, amount: money(done.refund_amount) });
      } catch (err) {
        onStale();
        throw err;
      }
    });

  const row = (label: string, value: number, note?: string) => (
    <div className="flex items-start justify-between gap-4">
      <dt>
        {label}
        {note && <span className="block text-sm text-zinc-600 dark:text-zinc-300">{note}</span>}
      </dt>
      <dd className="tabular-nums whitespace-nowrap" dir="ltr">
        {money(value)}
      </dd>
    </div>
  );
  return (
    <Modal title={t("title", { space: b.space_title })} onClose={onClose}>
      <p>
        {f.localTime(b.start_time, b.timezone)}. {q.is_late ? t("late", { count: b.cancel_free_days_before }) : t("free")}
      </p>
      {new Date(b.original_start_at) < new Date(b.start_time) && <p>{t("original", { time: f.localTime(b.original_start_at, b.timezone) })}</p>}
      <dl className="grid gap-3 rounded-2xl bg-zinc-900/[0.05] p-4 dark:bg-white/10">
        {row(t("paid"), b.total_price)}
        {row(t("adminFee"), q.admin_fee_amount, t("nonRefundable"))}
        {row(t("penalty"), q.cancel_penalty_amount, q.cancel_penalty_amount > 0 ? t("penaltyNote", { percent: f.percent(b.late_cancel_penalty_percent) }) : undefined)}
        <div className="flex items-start justify-between gap-4 border-t border-zinc-900/10 pt-3 text-lg font-semibold dark:border-white/10">
          <dt>
            {t("refund")}
            {q.tax_amount > 0 && <span className="block text-sm font-normal text-zinc-600 dark:text-zinc-300">{t("taxIncluded", { amount: money(q.tax_amount) })}</span>}
          </dt>
          <dd className="tabular-nums whitespace-nowrap" dir="ltr">
            {money(q.refund_amount)}
          </dd>
        </div>
      </dl>
      <FormError error={error} />
      <div className="flex flex-wrap gap-3">
        <button type="button" className="btn-danger" disabled={busy} onClick={submit}>
          {t("open")}
        </button>
        <button type="button" className="btn-quiet px-6" onClick={onClose}>
          {t("keep")}
        </button>
      </div>
    </Modal>
  );
}
