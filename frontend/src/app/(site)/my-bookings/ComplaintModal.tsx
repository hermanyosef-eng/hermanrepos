"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import type { MyBooking } from "@/lib/types";

/** Komplain wajib disertai 1–5 foto dan 1 video. */
export function ComplaintModal({ booking: b, onClose, onDone }: { booking: MyBooking; onClose: () => void; onDone: (message: string) => void }) {
  const t = useTranslations("complaints");
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await api(`/bookings/${b.id}/complaint`, { method: "POST", body: new FormData(event.currentTarget) });
      onDone(t("sent"));
    } catch (err) {
      setError(toApiError(err));
      setBusy(false);
    }
  }

  return (
    <Modal title={`${t("file")}: ${b.space_title}`} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-3">
        <FormError error={error} />
        <p className="text-sm">{t("fileIntro")}</p>
        <label className="field">
          {t("reason")}
          <textarea name="reason" required minLength={10} maxLength={1000} rows={4} className="glass-input" />
        </label>
        <label className="field">
          {t("amount")}
          <input type="number" name="amount" required min={1} max={b.total_price} className="glass-input" />
        </label>
        <label className="field">
          {t("photos")}
          <input type="file" name="photos" required multiple accept="image/jpeg,image/png,image/webp" />
        </label>
        <label className="field">
          {t("video")}
          <input type="file" name="video" required accept="video/mp4,video/webm" />
        </label>
        <button className="btn min-h-11" disabled={busy}>
          {busy ? t("sending") : t("send")}
        </button>
      </form>
    </Modal>
  );
}
