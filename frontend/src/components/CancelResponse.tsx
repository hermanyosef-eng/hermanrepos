"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Booking } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { ConfirmModal } from "./ConfirmModal";
import { FormError } from "./FormError";
import { Modal } from "./Modal";

interface Props {
  id: string;
  booking: Pick<Booking, "space_title" | "total_price" | "admin_fee_amount" | "card_fee_amount" | "currency">;
  /** Yang menjawab adalah customer-nya sendiri, jadi refundnya masuk ke saldonya. */
  mine?: boolean;
  onDone: (message: string) => void;
}

/** Tombol setuju dan tolak untuk satu permintaan pembatalan. Dua-duanya bertanya dulu, karena jawabannya tidak bisa diubah. */
export function CancelResponse({ id, booking, mine, onDone }: Props) {
  const t = useTranslations("cancellation");
  const f = useFormat();
  const kept = booking.admin_fee_amount + (booking.card_fee_amount ?? 0); // tidak ikut dikembalikan
  const [asking, setAsking] = useState<"approve" | "reject" | null>(null);
  const label = { space: booking.space_title };
  const { error, busy, run } = useSubmit((message) => {
    setAsking(null);
    onDone(message);
  });
  const approve = () =>
    void run(async () => {
      await api(`/cancellations/${id}/respond`, { method: "POST", body: { action: "approve" } });
      return t("approved", label);
    });
  function reject(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const reason = String(new FormData(e.currentTarget).get("reason"));
    void run(async () => {
      await api(`/cancellations/${id}/respond`, { method: "POST", body: { action: "reject", reason } });
      return t("declined", label);
    });
  }
  return (
    <div className="flex flex-wrap gap-2">
      <button type="button" className="btn px-5 py-2" aria-label={t("approveAria", label)} onClick={() => setAsking("approve")}>
        {t("approve")}
      </button>
      <button type="button" className="btn-quiet" aria-label={t("declineAria", label)} onClick={() => setAsking("reject")}>
        {t("decline")}
      </button>
      {asking === "approve" && (
        <ConfirmModal title={t("approveTitle", label)} confirm={t("approve")} dismiss={t("keep")} danger busy={busy} error={error} onConfirm={approve} onClose={() => setAsking(null)}>
          <div className="rounded-2xl bg-zinc-900/[0.05] p-4 dark:bg-white/10">
            <p>{t(mine ? "refundMine" : "refundCustomer")}</p>
            {/* Pembatalan yang disetujui dua pihak tidak kena denda; hanya biaya admin yang tidak kembali (AgreedRefund di booking-service). */}
            <p className="text-2xl font-semibold tabular-nums">{f.money(booking.total_price - kept, booking.currency)}</p>
            {kept > 0 && <p className="text-sm">{t("feeKept", { amount: f.money(kept, booking.currency) })}</p>}
          </div>
          <p>{t("approveNote")}</p>
        </ConfirmModal>
      )}
      {asking === "reject" && (
        <Modal title={t("declineTitle", label)} onClose={() => setAsking(null)}>
          <form onSubmit={reject} className="grid gap-4">
            <p>{t("declineNote")}</p>
            <label className="field">
              {t("declineReason")}
              <textarea name="reason" required minLength={5} maxLength={500} rows={3} dir="auto" className="glass-input" />
              <span className="field-hint">{t("declineReasonHint")}</span>
            </label>
            <FormError error={error} />
            <div className="flex flex-wrap gap-3">
              <button className="btn" disabled={busy}>
                {t("decline")}
              </button>
              <button type="button" className="btn-quiet px-6" onClick={() => setAsking(null)}>
                {t("keep")}
              </button>
            </div>
          </form>
        </Modal>
      )}
    </div>
  );
}
