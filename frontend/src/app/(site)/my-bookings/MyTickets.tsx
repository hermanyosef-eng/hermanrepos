"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { QRCodeSVG } from "qrcode.react";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { dayLabel } from "@/lib/eventDates";
import { zoneLabel } from "@/lib/hours";
import type { TicketOrder } from "@/lib/types";

/** Tiket event milik customer; QR-nya muncul sesudah lunas. */
export function MyTickets() {
  const t = useTranslations("admissions");
  const locale = useLocale();
  const [orders, setOrders] = useState<TicketOrder[]>([]);
  const [open, setOpen] = useState<TicketOrder | null>(null);

  useEffect(() => {
    api<TicketOrder[]>("/admissions/mine")
      .then((list) => setOrders(Array.isArray(list) ? list : []))
      .catch(() => undefined); // Booking tetap tampil walau tiket gagal dimuat.
  }, []);
  if (orders.length === 0) return null;

  const when = (o: TicketOrder) =>
    `${new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short", timeZone: o.timezone }).formatRange(new Date(o.start_time), new Date(o.end_time))} ${zoneLabel(o.timezone)}`;

  return (
    <section data-orders aria-label={t("mine")} className="grid gap-3">
      <h2 className="text-lg font-semibold">{t("mine")}</h2>
      <ul className="grid gap-3">
        {orders.map((o) => (
          <li key={o.id} className="glass-panel flex flex-wrap items-center justify-between gap-3 p-5">
            <p className="min-w-0 wrap-anywhere">
              {(o.status === "PAID" || o.status === "PENDING") && new Date(o.end_time) > new Date() ? (
                <Link href={`/events/${o.slug}`} dir="auto" className="block font-semibold underline">
                  {o.event_title}
                </Link>
              ) : (
                <span dir="auto" className="block font-semibold">
                  {o.event_title}
                </span>
              )}
              <span className="block text-sm">
                {o.quantity} × <span dir="auto">{o.type_name}</span> · {o.day ? dayLabel(o.day, locale) : t("allDays")}
                {o.session_name ? ` · ${o.session_name}, ${o.session_start}–${o.session_end}` : ""}
              </span>
              <span className="block text-sm">{when(o)}</span>
              <span className="block text-sm">{[o.venue, o.city].join(", ")}</span>
              {o.status !== "PAID" && <span className="block text-sm font-semibold">{t(o.status === "REFUNDED" && o.total === 0 ? "cancelled" : `status-${o.status}`)}</span>}
            </p>
            {o.status === "PAID" && (
              <button type="button" className="btn min-h-11 px-5" onClick={() => setOpen(o)}>
                {t("showQr")}
              </button>
            )}
            {o.status === "PENDING" && o.payment_url && (
              <a href={o.payment_url} className="btn min-h-11 px-5">
                {t("pay")}
              </a>
            )}
          </li>
        ))}
      </ul>
      {open && (
        <Modal title={open.event_title} onClose={() => setOpen(null)}>
          <ul className="grid justify-items-center gap-6">
            {open.codes.map((code, i) => (
              <li key={code} className="grid justify-items-center gap-2">
                <div className="rounded-2xl bg-white p-3">
                  <QRCodeSVG value={code} size={208} level="M" marginSize={1} title={t("qrAlt", { n: i + 1 })} />
                </div>
                <span className="font-semibold">{t("ticketNo", { n: i + 1, total: open.codes.length })}</span>
              </li>
            ))}
          </ul>
        </Modal>
      )}
    </section>
  );
}
