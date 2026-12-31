"use client";

import Link from "next/link";
import { Fragment, useEffect, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { BOOKING_BADGE } from "@/lib/status";
import type { Charge, MyBooking } from "@/lib/types";

/** Rincian pembelian satu booking, supaya tidak perlu mengunduh invoice. */
export function DetailModal({ booking: b, onClose }: { booking: MyBooking; onClose: () => void }) {
  const t = useTranslations();
  const f = useFormat();
  const [orders, setOrders] = useState<Charge[]>([]);
  const money = (n: number) => f.money(n, b.currency);

  useEffect(() => {
    if (!b.invoice_number) return; // Tagihan susulan hanya ada sesudah lunas.
    api<Charge[]>(`/bookings/${b.id}/orders`)
      .then((list) => setOrders(Array.isArray(list) ? list : []))
      .catch(() => undefined); // Rincian utamanya tetap tampil.
  }, [b.id, b.invoice_number]);

  const row = (label: string, value: ReactNode, note?: string) => (
    <div className="flex justify-between gap-4">
      <dt className="min-w-0 wrap-anywhere text-zinc-600 dark:text-zinc-300">
        <bdi>{label}</bdi>
        {note && <span className="block text-sm">{note}</span>}
      </dt>
      <dd className="text-end tabular-nums">{value}</dd>
    </div>
  );
  const amount = (label: string, value: number, note?: string) => row(label, <bdi dir="ltr">{money(value)}</bdi>, note);
  const section = "grid gap-2 border-t border-zinc-900/10 pt-4 dark:border-white/10";

  return (
    <Modal title={b.space_title} onClose={onClose}>
      <span className={`justify-self-start ${BOOKING_BADGE[b.status]}`}>{t(`bookings.status${b.status}`)}</span>
      {b.space_address && <p dir="auto" className="wrap-anywhere text-sm text-zinc-600 dark:text-zinc-300">{b.space_address}</p>}
      <dl className={section}>
        {row(t("detail.start"), <bdi>{f.localTime(b.start_time, b.timezone)}</bdi>)}
        {row(t("detail.end"), <bdi>{f.localTime(b.end_time, b.timezone)}</bdi>)}
        {row(t("detail.duration"), t("common.hours", { count: b.duration_hours }))}
        {b.created_at && row(t("detail.booked"), <bdi>{f.localTime(b.created_at, b.timezone)}</bdi>)}
        {b.invoice_number && row(t("detail.invoice"), <bdi>{b.invoice_number}</bdi>)}
        {b.payment_method && row(t("price.method"), t(`price.method-${b.payment_method as "qris"}`))}
      </dl>
      <section aria-label={t("price.title")} className={section}>
        <h3 className="font-semibold">{t("price.title")}</h3>
        <dl className="grid gap-2">
          {b.subtotal_amount !== undefined && amount(t("price.subtotal"), b.subtotal_amount)}
          {b.addons?.map((a) => (
            <Fragment key={a.addon_id}>
              {amount(`${a.name} × ${a.quantity}`, a.amount, a.unit_price !== undefined && a.quantity > 1 ? t("detail.each", { price: money(a.unit_price) }) : undefined)}
            </Fragment>
          ))}
          {!!b.discount_amount &&
            row(b.voucher_code ? t("detail.voucher", { code: b.voucher_code }) : t("price.lastMinute"), <bdi dir="ltr">−{money(b.discount_amount)}</bdi>)}
          {!!b.admin_fee_amount && amount(t("price.adminFee"), b.admin_fee_amount)}
          {!!b.card_fee_amount && amount(t("price.cardFee"), b.card_fee_amount)}
          {!!b.tax_amount && amount(t(`price.tax-${b.currency}`, { rate: f.percent(b.tax_rate ?? 0) }), b.tax_amount)}
          <div className="flex justify-between gap-4 border-t border-zinc-900/10 pt-3 text-lg font-semibold dark:border-white/10">
            <dt>{t("price.total")}</dt>
            <dd className="tabular-nums" dir="ltr">
              {money(b.total_price)}
            </dd>
          </div>
          {b.cancel_penalty_amount > 0 && amount(t("detail.penalty"), b.cancel_penalty_amount)}
          {b.refund_amount > 0 && amount(t("detail.refund"), b.refund_amount)}
        </dl>
      </section>
      {orders.length > 0 && (
        <section aria-label={t("detail.extra")} className={section}>
          <h3 className="font-semibold">{t("detail.extra")}</h3>
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("detail.extraNote")}</p>
          <ul className="grid gap-2 text-sm">
            {orders.map((o) => (
              <li key={o.id} className="flex flex-wrap justify-between gap-2">
                <span dir="auto" className="wrap-anywhere">
                  {o.kind === "EXTEND" ? t("packages.extend") : o.kind === "RESCHEDULE" ? t("orders.difference") : o.lines.map((l) => `${l.name} × ${l.quantity}`).join(", ")} · <bdi>{money(o.total)}</bdi>
                </span>
                <span className="font-semibold">{o.status === "PAID" && o.served_at ? t("orders.served") : t(`orders.status-${o.status}`)}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
      <div className="flex flex-wrap gap-2">
        {b.space_slug && (
          <Link href={`/spaces/${b.space_slug}`} className="btn-quiet min-h-11 px-5">
            {t("detail.space")}
          </Link>
        )}
        <button type="button" className="btn-quiet min-h-11 px-5" onClick={onClose}>
          {t("common.back")}
        </button>
      </div>
    </Modal>
  );
}
