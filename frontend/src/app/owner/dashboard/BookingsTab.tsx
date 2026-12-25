"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { CancelRequestModal } from "@/components/CancelRequestModal";
import { CancelResponse } from "@/components/CancelResponse";
import { Success } from "@/components/Success";
import { useFormat } from "@/lib/format";
import { CANCELLATION_BADGE } from "@/lib/status";
import type { CancellationDetail, Transaction } from "@/lib/types";

interface Props {
  transactions: Transaction[];
  cancellations: CancellationDetail[];
  token: string;
  onChanged: () => Promise<void>;
}

export function BookingsTab({ transactions, cancellations, token, onChanged }: Props) {
  const t = useTranslations("owner");
  const common = useTranslations("common");
  const cancellation = useTranslations("cancellation");
  const f = useFormat();
  const [done, setDone] = useState<string | null>(null);
  const [cancelling, setCancelling] = useState<Transaction | null>(null);
  const row = "flex flex-wrap items-start justify-between gap-3 border-t border-zinc-900/10 py-4 dark:border-white/10";
  const bookings = transactions.filter((b) => b.payout_status !== "REFUNDED");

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
                  {f.dateTime(c.booking.start_time)}, {common("hours", { count: c.booking.duration_hours })}, {f.rupiah(c.booking.total_price)}
                </p>
                <p className="wrap-anywhere">
                  {c.requester_role === "customer" ? t("reasonCustomer", { reason: c.reason }) : t("reasonOwner", { reason: c.reason })}
                </p>
              </div>
              {c.status === "PENDING_OWNER" ? (
                <CancelResponse id={c.id} label={c.booking.space_title} token={token} onDone={finished} />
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
                <p>{f.dateTime(b.start_time)}, {common("hours", { count: b.duration_hours })}</p>
              </div>
              {new Date(b.end_time) < new Date() ? (
                <p className="badge">{t("finished")}</p>
              ) : b.cancellation_status?.startsWith("PENDING") ? (
                <p className="badge-warning">{t("cancelProcessing")}</p>
              ) : (
                <button type="button" className="btn-quiet" aria-label={cancellation("requestAria", { space: `${b.space_title}, ${b.customer_name}` })} onClick={() => setCancelling(b)}>
                  {cancellation("request")}
                </button>
              )}
            </li>
          ))}
        </ul>
      </section>
      {cancelling && (
        <CancelRequestModal
          bookingId={cancelling.booking_id}
          spaceTitle={cancelling.space_title}
          token={token}
          onClose={() => setCancelling(null)}
          onDone={finished}
        >
          {t("cancelNote")}
        </CancelRequestModal>
      )}
    </div>
  );
}
