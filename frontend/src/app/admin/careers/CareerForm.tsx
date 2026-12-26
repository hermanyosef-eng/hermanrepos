"use client";

import { useTranslations } from "next-intl";
import type { FormEvent, ReactNode } from "react";
import { Check } from "@/components/Check";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import { EMPLOYMENT_TYPES } from "@/lib/careers";
import { fromInput, toInput } from "@/lib/inputTime";
import type { AdminCareer } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

/** job kosong berarti lowongan baru. */
export function CareerForm({ job, onClose, onSaved }: { job?: AdminCareer; onClose: () => void; onSaved: () => void }) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onSaved);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const text = (name: string) => String(form.get(name) ?? "").trim();
    void run(async () => {
      await api(job ? `/admin/careers/${job.id}` : "/admin/careers", {
        method: job ? "PATCH" : "POST",
        body: {
          title: text("title"),
          department: text("department") || null,
          location: text("location") || null,
          employment_type: text("employment_type"),
          description: text("description") || null,
          requirements: text("requirements"),
          apply_url: text("apply_url") || null,
          expires_at: fromInput(text("expires_at")),
          is_active: form.has("is_active"),
        },
      });
      return "";
    });
  }

  return (
    <Modal title={t(job ? "careers.editTitle" : "careers.add")} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
        <label className="field sm:col-span-2">
          {t("careers.jobTitle")}
          <input name="title" defaultValue={job?.title} required minLength={2} maxLength={150} dir="auto" className="glass-input" />
        </label>
        <label className="field">
          {t("careers.departmentField")}
          <input name="department" defaultValue={job?.department ?? ""} maxLength={80} dir="auto" placeholder="Engineering" className="glass-input" />
        </label>
        <label className="field">
          {t("careers.locationField")}
          <input name="location" defaultValue={job?.location ?? ""} maxLength={100} dir="auto" placeholder="Jakarta, Remote" className="glass-input" />
        </label>
        <label className="field sm:col-span-2">
          {t("careers.employmentType")}
          <select name="employment_type" defaultValue={job?.employment_type ?? "FULL_TIME"} className="glass-input">
            {EMPLOYMENT_TYPES.map((type) => (
              <option key={type} value={type}>
                {t(`careers.type-${type}`)}
              </option>
            ))}
          </select>
        </label>
        <label className="field sm:col-span-2">
          {t("careers.descriptionField")}
          <textarea name="description" defaultValue={job?.description ?? ""} rows={4} maxLength={10_000} dir="auto" className="glass-input" />
        </label>
        <Hinted id="requirements-hint" hint={t("careers.requirementsHint")}>
          <label className="field">
            {t("careers.requirements")}
            <textarea name="requirements" defaultValue={job?.requirements} required rows={6} maxLength={10_000} dir="auto" aria-describedby="requirements-hint" className="glass-input" />
          </label>
        </Hinted>
        <Hinted id="apply-hint" hint={t("careers.applyHint")}>
          <label className="field">
            {t("careers.applyLink")}
            <input name="apply_url" defaultValue={job?.apply_url?.replace(/^mailto:/, "") ?? ""} maxLength={2000} dir="ltr" placeholder="https://" aria-describedby="apply-hint" className="glass-input" />
          </label>
        </Hinted>
        <Hinted id="expires-hint" hint={`${t("banners.endsHint")}. ${t("banners.scheduleHint")}`}>
          <label className="field">
            {t("banners.endsAt")}
            <input name="expires_at" type="datetime-local" defaultValue={toInput(job?.expires_at)} aria-describedby="expires-hint" className="glass-input" />
          </label>
        </Hinted>
        <Check name="is_active" label={t("banners.activate")} on={job?.is_active ?? true} />
        <div className="grid gap-4 sm:col-span-2">
          <FormError error={error} />
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" className="btn-quiet px-6 py-3" onClick={onClose}>
              {t("common.cancel")}
            </button>
            <button className="btn" disabled={busy}>
              {t("common.save")}
            </button>
          </div>
        </div>
      </form>
    </Modal>
  );
}

function Hinted({ id, hint, children }: { id: string; hint: string; children: ReactNode }) {
  return (
    <div className="grid gap-1.5 sm:col-span-2">
      {children}
      <p id={id} className="field-hint text-zinc-600 dark:text-zinc-300">
        {hint}
      </p>
    </div>
  );
}
