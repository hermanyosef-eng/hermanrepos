"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Booking } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { ConfirmModal } from "./ConfirmModal";

interface Props {
  id: string;
  booking: Pick<Booking, "space_title" | "total_price" | "admin_fee_amount" | "currency">;
  /** Yang menjawab adalah customer-nya sendiri, jadi refundnya masuk ke saldonya. */
  mine?: boolean;
  onDone: (message: string) => void;
}

/** Tombol setuju dan tolak untuk satu permintaan pembatalan. Dua-duanya bertanya dulu, karena jawabannya tidak bisa diubah. */
export function CancelResponse({ id, booking, mine, onDone }: Props) {
  const t = useTranslations("cancellation");
  const f = useFormat();
  const [asking, setAsking] = useState<"approve" | "reject" | null>(null);
  const label = { space: booking.space_title };
  const { error, busy, run } = useSubmit((message) => {
    setAsking(null);
    onDone(message);
  });
  const respond = (action: "approve" | "reject") =>
    void run(async () => {
      await api(`/cancellations/${id}/respond`, { method: "POST", body: { action } });
      return action === "approve" ? t("approved", label) : t("declined", label);
    });
  return (
    <div className="flex flex-wrap gap-2">
      <button type="button" className="btn px-5 py-2" aria-label={t("approveAria", label)} onClick={() => setAsking("approve")}>
        {t("approve")}
      </button>
      <button type="button" className="btn-quiet" aria-label={t("declineAria", label)} onClick={() => setAsking("reject")}>
        {t("decline")}
      </button>
      {asking && (
        <ConfirmModal
          title={t(asking === "approve" ? "approveTitle" : "declineTitle", label)}
          confirm={t(asking === "approve" ? "approve" : "decline")}
          dismiss={t("keep")}
          danger={asking === "approve"}
          busy={busy}
          error={error}
          onConfirm={() => respond(asking)}
          onClose={() => setAsking(null)}
        >
          {asking === "approve" ? (
            <>
              <div className="rounded-2xl bg-zinc-900/[0.05] p-4 dark:bg-white/10">
                <p>{t(mine ? "refundMine" : "refundCustomer")}</p>
                {/* Pembatalan yang disetujui dua pihak tidak kena denda; hanya biaya admin yang tidak kembali (AgreedRefund di booking-service). */}
                <p className="text-2xl font-semibold tabular-nums">{f.money(booking.total_price - booking.admin_fee_amount, booking.currency)}</p>
                {booking.admin_fee_amount > 0 && <p className="text-sm">{t("feeKept", { amount: f.money(booking.admin_fee_amount, booking.currency) })}</p>}
              </div>
              <p>{t("approveNote")}</p>
            </>
          ) : (
            <p>{t("declineNote")}</p>
          )}
        </ConfirmModal>
      )}
    </div>
  );
}
