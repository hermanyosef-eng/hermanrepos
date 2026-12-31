"use client";

import { type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import type { MyBooking } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

/** Data perusahaan yang dicantumkan di kwitansi, untuk reimburse. */
export function BillingModal({ booking: b, onClose, onDone }: { booking: MyBooking; onClose: () => void; onDone: (message: string) => void }) {
  const t = useTranslations("billing");
  const { error, busy, run } = useSubmit(onDone);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      await api(`/bookings/${b.id}/billing`, { method: "PUT", body });
      return t("saved");
    });
  }

  return (
    <Modal title={`${t("open")}: ${b.space_title}`} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-3">
        <p className="text-sm">{t("hint")}</p>
        <label className="field">
          {t("name")}
          <input name="company_name" maxLength={150} autoComplete="organization" defaultValue={b.billing?.company_name} className="glass-input" />
        </label>
        <label className="field">
          {t("taxId")}
          <input name="tax_id" maxLength={30} defaultValue={b.billing?.tax_id} className="glass-input" />
        </label>
        <label className="field">
          {t("address")}
          <textarea name="address" maxLength={300} rows={3} defaultValue={b.billing?.address} className="glass-input" />
        </label>
        <FormError error={error} />
        <button className="btn justify-self-start" disabled={busy}>
          {t("save")}
        </button>
      </form>
    </Modal>
  );
}
