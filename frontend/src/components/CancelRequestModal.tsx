"use client";

import type { FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import type { Cancellation } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { FormError } from "./FormError";
import { Modal } from "./Modal";

const WAITING = ["PENDING_OWNER", "PENDING_CUSTOMER", "PENDING_ADMIN"] as const;

interface Props {
  bookingId: string;
  spaceTitle: string;
  token: string;
  /** Penjelasan siapa yang harus menyetujui. */
  children: string;
  onClose: () => void;
  onDone: (message: string) => void;
}

/** Formulir pengajuan pembatalan, dipakai customer dan pemilik space. */
export function CancelRequestModal({ bookingId, spaceTitle, token, children, onClose, onDone }: Props) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onDone);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      const c = await api<Cancellation>(`/bookings/${bookingId}/cancel-request`, { method: "POST", token, body });
      const waiting = WAITING.find((s) => s === c.status);
      return waiting ? t(`cancellation.sent${waiting}`) : t("cancellation.sent");
    });
  }

  return (
    <Modal title={t("cancellation.title", { space: spaceTitle })} onClose={onClose}>
      <p>{children}</p>
      <form onSubmit={submit} className="grid gap-4">
        <label className="field">
          {t("cancellation.reason")}
          <textarea name="reason" required minLength={5} maxLength={500} rows={3} className="glass-input" />
        </label>
        <FormError error={error} />
        <div className="flex flex-wrap gap-3">
          <button className="btn" disabled={busy}>
            {t("cancellation.request")}
          </button>
          <button type="button" className="btn-quiet px-6" onClick={onClose}>
            {t("common.back")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
