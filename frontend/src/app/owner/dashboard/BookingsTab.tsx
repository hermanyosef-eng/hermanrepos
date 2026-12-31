"use client";

import { useState, type ComponentProps } from "react";
import { useTranslations } from "next-intl";
import { AccessNoteModal } from "@/components/AccessNoteModal";
import { CancelRequestModal } from "@/components/CancelRequestModal";
import { CancelResponse } from "@/components/CancelResponse";
import { Pager } from "@/components/Pager";
import { Success } from "@/components/Success";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { CANCELLATION_BADGE } from "@/lib/status";
import type { CancellationDetail, Transaction } from "@/lib/types";

interface Props {
  transactions: Transaction[];
  cancellations: CancellationDetail[];
  onChanged: () => Promise<void>;
  pager?: ComponentProps<typeof Pager>;
}

export function BookingsTab({ transactions, cancellations, onChanged, pager }: Props) {
  const t = useTranslations("owner");
  const common = useTranslations("common");
  const cancellation = useTranslations("cancellation");
  const mine = useTranslations("bookings");
  const access = useTranslations("access");
  const f = useFormat();
  const [done, setDone] = useState<string | null>(null);
  const [cancelling, setCancelling] = useState<Transaction | null>(null);
  const [noting, setNoting] = useState<Transaction | null>(null);
  const row = "flex flex-wrap items-start justify-between gap-3 border-t border-zinc-900/10 py-4 dark:border-white/10";
  const bookings = transactions.filter((b) => b.payout_status !== "REFUNDED" && b.cancel_penalty_amount === 0);

  function finished(message: string) {
    setCancelling(null);
    setDone(message);
    void onChanged();
  }

  return (
    <div className="grid gap-5">
      <Success>{done}</Success>
      <section className="glass-panel p-6 sm:p-8">
        <h2 className="mb-3">{t("requests")}</h2>
        {cancellations.length === 0 && <p>{t("noRequests")}</p>}
        <ul>
          {cancellations.map((c) => (
            <li key={c.id} className={row}>
              <div className="min-w-0 flex-1 basis-64">
                <p className="font-semibold">
                  {c.booking.space_title}, {c.customer_name || t("customer")}
                </p>
                <p>
                  {f.localTime(c.booking.start_time, c.booking.timezone)}, {common("hours", { count: c.booking.duration_hours })}, {f.money(c.booking.total_price, c.booking.currency)}
                </p>
                <p className="wrap-anywhere">
                  {!c.reason ? t("cancelledByCustomer") : c.requester_role === "customer" ? t("reasonCustomer", { reason: c.reason }) : t("reasonOwner", { reason: c.reason })}
                </p>
                {c.response_note && <p className="wrap-anywhere">{mine("declineReason", { reason: c.response_note })}</p>}
              </div>
              {c.status === "PENDING_OWNER" ? (
                <CancelResponse id={c.id} booking={c.booking} onDone={finished} />
              ) : (
                <p className={CANCELLATION_BADGE[c.status]}>{t(`status${c.status}`)}</p>
              )}
            </li>
          ))}
        </ul>
      </section>
      <section className="glass-panel p-6 sm:p-8">
        <h2 className="mb-3">{t("bookings")}</h2>
        {bookings.length === 0 && <p>{t("noBookings")}</p>}
        <ul>
          {bookings.map((b) => (
            <li key={b.booking_id} className={row}>
              <div>
                <p className="font-semibold">
                  {b.space_title}, {b.customer_name || t("customer")}
                </p>
                <p>{f.localTime(b.start_time, b.timezone)}, {common("hours", { count: b.duration_hours })}</p>
              </div>
              {new Date(b.end_time) < new Date() ? (
                <p className="badge">{t("finished")}</p>
              ) : b.cancellation_status?.startsWith("PENDING") ? (
                <p className="badge-warning">{t("cancelProcessing")}</p>
              ) : (
                <div className="flex flex-wrap gap-2">
                  <button type="button" className="btn-quiet" onClick={() => setNoting(b)}>
                    {access("title")}
                  </button>
                  <button type="button" className="btn-quiet" aria-label={cancellation("requestAria", { space: `${b.space_title}, ${b.customer_name}` })} onClick={() => setCancelling(b)}>
                    {cancellation("request")}
                  </button>
                </div>
              )}
            </li>
          ))}
        </ul>
        {pager && <Pager {...pager} />}
      </section>
      {noting && (
        <AccessNoteModal
          title={`${access("title")}: ${noting.space_title}`}
          load={async () => (await api<{ note: string }>(`/owner/bookings/${noting.booking_id}/access-note`)).note}
          save={(note) => api(`/owner/bookings/${noting.booking_id}/access-note`, { method: "PUT", body: { note } })}
          onClose={() => setNoting(null)}
          onSaved={(message) => {
            setNoting(null);
            setDone(message);
          }}
        />
      )}
      {cancelling && (
        <CancelRequestModal
          bookingId={cancelling.booking_id}
          spaceTitle={cancelling.space_title}
          onClose={() => setCancelling(null)}
          onDone={finished}
        >
          {t("cancelNote")}
        </CancelRequestModal>
      )}
    </div>
  );
}
