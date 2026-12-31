"use client";

import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { cancellable, JobList } from "@/components/JobList";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import type { TalentJob } from "@/lib/talent";
import { useSubmit } from "@/lib/useSubmit";

export function MyJobs() {
  const t = useTranslations("talent");
  const [jobs, setJobs] = useState<TalentJob[] | null>(null);
  const [rating, setRating] = useState<TalentJob | null>(null);
  const load = useCallback(async () => setJobs(await api<TalentJob[]>("/jobs")), []);
  const { error, busy, run } = useSubmit(() => undefined);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- cukup sekali saat halaman dibuka
  useEffect(() => void run(async () => (await load(), "")), [load]);

  return (
    <div className="grid grid-cols-1 gap-5">
      <h1>{t("myJobs")}</h1>
      <FormError error={error} />
      {!jobs && !error && <p role="status">{t("loading")}</p>}
      {jobs && (
        <JobList
          jobs={jobs}
          busy={busy}
          actions={(job) => [
            ...(job.can_review ? [{ label: t(job.my_rating ? "editReview" : "review"), run: () => setRating(job) }] : []),
            ...(cancellable(job) ? [{ label: t("cancel"), run: () => void run(async () => (await api(`/jobs/${job.id}/cancel`, { method: "PATCH" }), await load(), "")) }] : []),
          ]}
        />
      )}
      {rating && (
        <Modal title={`${t("review")}: ${rating.other.name}`} onClose={() => setRating(null)}>
          <form
            action={(form) =>
              void run(async () => {
                await api(`/jobs/${rating.id}/review`, { method: "POST", body: { rating: Number(form.get("rating")), comment: form.get("comment") } });
                setRating(null);
                await load();
                return "";
              })
            }
            className="grid gap-3"
          >
            <label className="field">
              {t("yourRating")}
              <select name="rating" defaultValue={rating.my_rating || 5} className="glass-input">
                {[5, 4, 3, 2, 1].map((n) => (
                  <option key={n} value={n}>
                    {"★".repeat(n)} ({t("stars", { count: n })})
                  </option>
                ))}
              </select>
            </label>
            <label className="field">
              {t("yourReview")}
              <textarea name="comment" maxLength={1000} rows={4} defaultValue={rating.my_comment} className="glass-input" />
            </label>
            <FormError error={error} />
            <button className="btn min-h-11" disabled={busy}>
              {t("send")}
            </button>
          </form>
        </Modal>
      )}
    </div>
  );
}
