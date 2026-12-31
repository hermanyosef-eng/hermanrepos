"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { JobStatus, TalentJob } from "@/lib/talent";

/** Daftar job, untuk customer dan talent. Tombol per baris ditentukan halamannya. */
export function JobList({ jobs, busy, actions }: { jobs: TalentJob[]; busy: boolean; actions: (job: TalentJob) => { label: string; run: () => void }[] }) {
  const t = useTranslations("talent");
  const f = useFormat();
  if (!jobs.length) return <p role="status" className="glass-panel p-6">{t("noJobs")}</p>;
  return (
    <ul className="glass-panel divide-y divide-zinc-900/10 px-5 dark:divide-white/10">
      {jobs.map((job) => (
        <li key={job.id} className="flex flex-col gap-3 py-4 md:flex-row md:items-center">
          <div className="grid min-w-0 flex-1 gap-1">
            <p className="font-semibold">
              <span dir="auto">{job.title}</span> · <span className="tabular-nums">{f.money(job.price, job.currency)}</span>
            </p>
            <p className="text-sm">
              <Link href={`/talent/${job.talent_slug}`} className="underline underline-offset-4">
                <span dir="auto">{job.other.name}</span>
              </Link>{" "}
              · {job.job_date} · {t("hours", { count: job.duration_hours })}
              {job.location && ` · ${job.location}`}
            </p>
            {job.note && <p dir="auto" className="text-sm wrap-anywhere text-zinc-600 dark:text-zinc-400">{job.note}</p>}
            {job.rejection_reason && <p dir="auto" className="text-sm wrap-anywhere">{job.rejection_reason}</p>}
            {job.my_rating > 0 && (
              <p dir="auto" className="text-sm wrap-anywhere">
                {t("stars", { count: job.my_rating })}
                {job.my_comment && `: ${job.my_comment}`}
              </p>
            )}
            {(job.other.email || job.other.phone) && (
              <p dir="ltr" className="flex flex-wrap gap-x-4 text-sm font-semibold">
                {job.other.phone && <a href={`tel:${job.other.phone}`}>{job.other.phone}</a>}
                {job.other.email && <a href={`mailto:${job.other.email}`}>{job.other.email}</a>}
              </p>
            )}
          </div>
          <span className="badge-info self-start md:self-center">{t(`job-${job.status as JobStatus}`)}</span>
          <div className="flex flex-wrap gap-2">
            {actions(job).map((a) => (
              <button key={a.label} type="button" className="btn-quiet min-h-11" disabled={busy} onClick={a.run}>
                {a.label}
              </button>
            ))}
          </div>
        </li>
      ))}
    </ul>
  );
}

/** Job masih bisa dibatalkan sampai sehari sebelumnya. Backend yang menegakkan. */
export const cancellable = (job: TalentJob) => (job.status === "REQUESTED" || job.status === "CONFIRMED") && job.job_date > new Date().toLocaleDateString("en-CA");
