"use client";

import { useTranslations } from "next-intl";
import { useState, type FormEvent } from "react";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { fromInput, toInput } from "@/lib/inputTime";
import type { AdminCareer } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

const DAY_MS = 86_400_000;

/** Menayangkan ulang lowongan yang kedaluwarsa dengan memberinya tanggal baru. */
export function ExtendForm({ job, onClose, onSaved }: { job: AdminCareer; onClose: () => void; onSaved: () => void }) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onSaved);
  const [now] = useState(() => Date.now());

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const expires = String(new FormData(e.currentTarget).get("expires_at") ?? "");
    void run(async () => {
      await api(`/admin/careers/${job.id}`, { method: "PATCH", body: { expires_at: fromInput(expires) } });
      return "";
    });
  }

  return (
    <Modal title={t("careers.extendTitle", { title: job.title })} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4">
        <p>{t("careers.extendNote")}</p>
        <div className="grid gap-1.5">
          <label className="field">
            {t("careers.newDeadline")}
            <input
              name="expires_at"
              type="datetime-local"
              required
              min={toInput(new Date(now + 60_000).toISOString())}
              defaultValue={toInput(new Date(now + 30 * DAY_MS).toISOString())}
              aria-describedby="extend-hint"
              className="glass-input"
            />
          </label>
          <p id="extend-hint" className="field-hint text-zinc-600 dark:text-zinc-300">
            {t("banners.scheduleHint")}
          </p>
        </div>
        <FormError error={error} />
        <div className="flex flex-wrap justify-end gap-2">
          <button type="button" className="btn-quiet px-6 py-3" onClick={onClose}>
            {t("common.cancel")}
          </button>
          <button className="btn" disabled={busy}>
            {t("careers.extendAction")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
