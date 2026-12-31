"use client";

import { CalendarPlus, ChevronDown, CreditCard, Download, QrCode, Star } from "lucide-react";
import Link from "next/link";
import { useRef, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { CancelResponse } from "@/components/CancelResponse";
import { ContactOwnerButton } from "@/components/ContactOwnerButton";
import { FormError } from "@/components/FormError";
import { HostContact } from "@/components/HostContact";
import { InactiveButton } from "@/components/InactiveButton";
import { api } from "@/lib/api";
import { googleCalendarUrl } from "@/lib/calendar";
import { download } from "@/lib/download";
import { useFormat } from "@/lib/format";
import { BOOKING_BADGE } from "@/lib/status";
import { canComplain } from "@/lib/complaints";
import { BillingModal } from "./BillingModal";
import { DetailModal } from "./DetailModal";
import { ExtendModal } from "./ExtendModal";
import { SplitBillModal } from "./SplitBillModal";
import { OrderModal } from "./OrderModal";
import type { MyBooking } from "@/lib/types";
import { clock, useCountdown } from "@/lib/useCountdown";
import { useDismiss } from "@/lib/useDismiss";
import { useSubmit } from "@/lib/useSubmit";

interface Props {
  booking: MyBooking;
  onReschedule: () => void;
  onCheckin: () => void;
  onReview: () => void;
  onCancel: () => void;
  onComplain: () => void;
  onDone: (message: string) => void;
}

export function BookingCard({ booking: b, onReschedule, onCheckin, onReview, onCancel, onComplain, onDone }: Props) {
  const t = useTranslations();
  const f = useFormat();
  const locale = useLocale();
  const [open, setOpen] = useState(false);
  const [billing, setBilling] = useState(false);
  const [splitting, setSplitting] = useState(false);
  const [ordering, setOrdering] = useState(false);
  const [detail, setDetail] = useState(false);
  const [extending, setExtending] = useState(false);
  const menu = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  useDismiss(open, menu, trigger, () => setOpen(false));
  const file = useSubmit(() => undefined);
  const c = b.cancellation;
  const left = useCountdown(b.payable_until);
  const payable = left > 0;
  const waiting = !!c?.status.startsWith("PENDING");
  const upcoming = (b.status === "CONFIRMED" || b.status === "CHECKED_IN") && new Date(b.end_time) > new Date();
  const moved = b.status === "CONFIRMED" && b.reschedule_count > 0;
  const label = { space: b.space_title };
  const quiet = "btn-quiet relative z-10 min-h-11 gap-2";
  const primary = "btn relative z-10 min-h-11 gap-2 px-5 py-2";
  const ticket = b.status === "CONFIRMED" && upcoming;

  const save = (path: string, filename: string) =>
    void file.run(async () => {
      await download(`/bookings/${b.id}/${path}`, filename);
      return "";
    });

  const pay = () =>
    void file.run(async () => {
      const { payment_url } = await api<{ payment_url: string }>(`/bookings/${b.id}/payment`);
      window.location.assign(payment_url);
      return "";
    });

  const hasPrimary = !!(payable || ticket || b.can_review);
  const hasMore = !!(b.cancel_quote || upcoming || b.invoice_number || hasPrimary);
  const again = b.space_available ? (
    <Link href={`/spaces/${b.space_slug}`} aria-label={t("bookings.againAria", label)} className={hasPrimary ? quiet : primary}>
      {t("bookings.again")}
    </Link>
  ) : (
    <InactiveButton className="relative z-10 min-h-11 px-5 py-2" />
  );

  return (
    <li id={`booking-${b.id}`} className={`glass-panel relative ${open ? "z-20" : ""} grid scroll-mt-28 gap-4 p-5 transition-all duration-300 has-[h2_button:hover]:bg-white/85 dark:has-[h2_button:hover]:bg-zinc-900/75`}>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2>
            {/* Area klik tombol diperluas ke seluruh kartu; tombol lain berada di atasnya. */}
            <button type="button" className="text-start after:absolute after:inset-0 after:rounded-[28px]" onClick={() => setDetail(true)}>
              {b.space_title}
            </button>
          </h2>
          <p className="text-zinc-500 dark:text-zinc-400"><bdi>{f.localTime(b.start_time, b.timezone)}</bdi>, {t("common.hours", { count: b.duration_hours })}</p>
          <p className="font-semibold">{f.money(b.total_price, b.currency)}</p>
          {!!b.addons?.length && (
            <p dir="auto" className="wrap-anywhere text-sm text-zinc-500 dark:text-zinc-400">
              {b.addons.map((a) => `${a.name} × ${a.quantity}`).join(", ")}
            </p>
          )}
          {b.checked_in_at && (
            <p className="text-sm font-semibold text-emerald-800 dark:text-emerald-300">
              {t.rich("checkin.arrived", { time: () => <bdi>{f.localTime(b.checked_in_at!, b.timezone)}</bdi> })}
            </p>
          )}
          {b.invoice_number && (
            <p className="text-sm text-zinc-500 dark:text-zinc-400">
              <bdi>{b.invoice_number}</bdi>
            </p>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <span className={moved ? "badge-info" : BOOKING_BADGE[b.status]}>{t(`bookings.status${moved ? "RESCHEDULED" : b.status}`)}</span>
        </div>
      </div>
      {b.status === "CANCELLED" && b.invoice_number ? (
        <div className="rounded-2xl bg-zinc-900/[0.05] p-4 dark:bg-white/10">
          <p className="font-semibold">{t("bookings.refunded", { amount: f.money(b.refund_amount, b.currency) })}</p>
          {b.cancel_penalty_amount > 0 && <p>{t("bookings.penalized", { amount: f.money(b.cancel_penalty_amount, b.currency) })}</p>}
          {c?.reason && <p className="wrap-anywhere">{t("bookings.reason", { reason: c.reason })}</p>}
        </div>
      ) : (
        c && (
          <div className={`relative z-10 grid gap-3 rounded-2xl p-4 ${waiting ? "bg-amber-500/15" : "bg-zinc-900/[0.05] dark:bg-white/10"}`}>
            <div>
              <p className="font-semibold">{t(`bookings.cancel${c.status}`)}</p>
              {c.reason && <p className="wrap-anywhere">{t("bookings.reason", { reason: c.reason })}</p>}
              {c.response_note && <p className="wrap-anywhere">{t("bookings.declineReason", { reason: c.response_note })}</p>}
            </div>
            {c.status === "PENDING_CUSTOMER" && <CancelResponse id={c.id} booking={b} mine onDone={onDone} />}
          </div>
        )
      )}
      {b.access_note && (
        <div className="relative z-10 rounded-2xl bg-emerald-500/15 p-4">
          <p className="text-sm font-semibold">{t("access.title")}</p>
          <p dir="auto" className="wrap-anywhere whitespace-pre-line">{b.access_note}</p>
        </div>
      )}
      {b.status === "PENDING_PAYMENT" && (
        <p className="text-sm font-semibold text-amber-800 dark:text-amber-300">
          {payable ? t.rich("bookings.payUntil", { time: () => <bdi>{f.shortTime(b.payable_until!)}</bdi> }) : t("bookings.payExpired")}
          {payable && (
            <span role="timer" className="block text-2xl tabular-nums">
              {t.rich("bookings.payLeft", { time: () => <bdi>{clock(left)}</bdi> })}
            </span>
          )}
        </p>
      )}
      <div className="flex flex-wrap items-center gap-2">
        {payable && (
          <button type="button" className={primary} aria-label={t("bookings.payAria", label)} disabled={file.busy} onClick={pay}>
            <CreditCard className="size-4.5" strokeWidth={1.75} aria-hidden />
            {t("bookings.pay")}
          </button>
        )}
        {ticket && (
          <button type="button" className={primary} aria-label={t("checkin.showAria", label)} onClick={onCheckin}>
            <QrCode className="size-4.5" strokeWidth={1.75} aria-hidden />
            {t("checkin.show")}
          </button>
        )}
        {b.can_review && (
          <button type="button" className={primary} aria-label={t("reviews.openAria", label)} onClick={onReview}>
            <Star className="size-4.5" strokeWidth={1.75} aria-hidden />
            {t("reviews.open")}
          </button>
        )}
        {!hasPrimary && again}
        {canComplain(b) && (
          <button type="button" className={quiet} aria-label={t("complaints.openAria", label)} onClick={onComplain}>
            {t("complaints.file")}
          </button>
        )}
        {b.space_available && <ContactOwnerButton spaceId={b.space_id} spaceTitle={b.space_title} returnTo="/my-bookings" className="relative z-10 min-h-11" />}
        {hasMore && (
          <div ref={menu} className="sm:contents">
            <button ref={trigger} type="button" className={`${quiet} sm:hidden`} aria-expanded={open} aria-label={t("bookings.moreAria", label)} onClick={() => setOpen(!open)}>
              {t("bookings.more")}
              <ChevronDown className={`size-4.5 transition-transform duration-300 ${open ? "rotate-180" : ""}`} strokeWidth={1.75} aria-hidden />
            </button>
            {/* Mulai sm semua tombolnya berjajar langsung di kartu. */}
            <div
              onClick={() => setOpen(false)}
              className={`sm:contents ${open ? "" : "max-sm:hidden"} max-sm:absolute max-sm:inset-x-5 max-sm:z-20 max-sm:mt-2 max-sm:grid max-sm:gap-2 max-sm:rounded-3xl max-sm:border max-sm:border-white/60 max-sm:bg-white max-sm:p-3 max-sm:shadow-xl dark:max-sm:border-white/10 dark:max-sm:bg-zinc-900`}
            >
              {b.cancel_quote && (
                <button
                  type="button"
                  className={quiet}
                  disabled={!b.can_reschedule}
                  aria-label={t("reschedule.openAria", label)}
                  aria-describedby={b.can_reschedule ? undefined : `deadline-${b.id}`}
                  onClick={onReschedule}
                >
                  {t("reschedule.open")}
                </button>
              )}
              {upcoming && (
                <>
                  <a href={googleCalendarUrl(b)} target="_blank" rel="noopener noreferrer" aria-label={t("bookings.googleAria", label)} className={quiet}>
                    <CalendarPlus className="size-4.5" strokeWidth={1.75} aria-hidden />
                    {t("bookings.google")}
                  </a>
                  <button type="button" className={quiet} aria-label={t("bookings.icsAria", label)} disabled={file.busy} onClick={() => save("calendar.ics", `${b.invoice_number}.ics`)}>
                    <Download className="size-4.5" strokeWidth={1.75} aria-hidden />
                    <span dir="ltr">.ics</span>
                  </button>
                </>
              )}
              {upcoming && (
                <button type="button" className={quiet} onClick={() => setExtending(true)}>
                  {t("packages.extend")}
                </button>
              )}
              {b.can_order && (
                <button type="button" className={quiet} onClick={() => setOrdering(true)}>
                  {t("orders.title")}
                </button>
              )}
              {b.invoice_number && b.status !== "CANCELLED" && (
                <button type="button" className={quiet} onClick={() => setSplitting(true)}>
                  {t("split.title")}
                </button>
              )}
              {b.can_bill && (
                <button type="button" className={quiet} onClick={() => setBilling(true)}>
                  {t("billing.open")}
                </button>
              )}
              {b.invoice_number && (
                <button
                  type="button"
                  className={quiet}
                  aria-label={t("bookings.invoiceAria", label)}
                  disabled={file.busy}
                  onClick={() => save(`receipt?lang=${locale}`, `${b.invoice_number}.pdf`)}
                >
                  <Download className="size-4.5" strokeWidth={1.75} aria-hidden />
                  {t("bookings.invoice")}
                </button>
              )}
              {hasPrimary && again}
              {b.cancel_quote && (
                <button type="button" className={`${quiet} text-rose-700 dark:text-rose-300`} aria-label={t("cancellation.openAria", label)} onClick={onCancel}>
                  {t("cancellation.open")}
                </button>
              )}
            </div>
          </div>
        )}
      </div>
      {(upcoming || b.reschedule_count > 0) && b.status !== "CANCELLED" && (
        <p className="text-sm">
          {t("reschedule.quota", { left: Math.max(1 - b.reschedule_count, 0) })}
          {b.reschedule_count > 0 && ` · ${t("reschedule.original", { time: f.localTime(b.original_start_at, b.timezone) })}`}
        </p>
      )}
      {b.host_contact && <HostContact contact={b.host_contact} />}
      {b.cancel_quote && !b.can_reschedule && (
        <p id={`deadline-${b.id}`} className="text-sm text-zinc-600 dark:text-zinc-300">
          {b.reschedule_count > 0 ? t("reschedule.used") : b.space_serving ? t("reschedule.closed", { count: b.reschedule_deadline_days }) : t("reschedule.inactive")}
        </p>
      )}
      <FormError error={file.error} />
      {extending && (
        <ExtendModal
          booking={b}
          onClose={() => setExtending(false)}
          onDone={(message) => {
            setExtending(false);
            onDone(message);
          }}
        />
      )}
      {detail && <DetailModal booking={b} onClose={() => setDetail(false)} />}
      {ordering && <OrderModal booking={b} onClose={() => setOrdering(false)} onPaid={() => onDone(t("orders.paid"))} />}
      {splitting && <SplitBillModal booking={b} onClose={() => setSplitting(false)} />}
      {billing && (
        <BillingModal
          booking={b}
          onClose={() => setBilling(false)}
          onDone={(message) => {
            setBilling(false);
            onDone(message);
          }}
        />
      )}
    </li>
  );
}
