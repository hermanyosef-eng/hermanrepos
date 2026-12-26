"use client";

import { Building2, ChevronDown, LayoutGrid } from "lucide-react";
import Link from "next/link";
import { useTimeZone, useTranslations } from "next-intl";
import { useState } from "react";
import { Pills } from "@/components/Pills";
import { SearchField } from "@/components/SearchField";
import { requirementList } from "@/lib/careers";
import { matchesFaq } from "@/lib/faqs";
import { useFormat } from "@/lib/format";
import type { Career } from "@/lib/types";

/** Semua lowongan yang tayang sudah ada di halaman, jadi pencariannya tidak perlu request lagi. Aturannya sama dengan ?q= di GET /careers. */
export function CareerList({ jobs }: { jobs: Career[] }) {
  const t = useTranslations();
  const [query, setQuery] = useState("");
  const [department, setDepartment] = useState("");

  const departments = [...new Set(jobs.flatMap((j) => j.department ?? []))].sort((a, b) => a.localeCompare(b));
  const pills = [{ value: "", label: t("common.all"), icon: LayoutGrid }, ...departments.map((d) => ({ value: d, label: d, icon: Building2 }))];
  const shown = jobs.filter((j) => (!department || j.department === department) && (!query || matchesFaq(query, j.title, j.requirements, j.location ?? "")));

  if (jobs.length === 0) {
    return (
      <div className="glass-panel grid justify-items-start gap-2 p-6 sm:p-8">
        <h2>{t("careers.none")}</h2>
        <p>{t("careers.noneNote")}</p>
      </div>
    );
  }
  return (
    <>
      <SearchField label={t("careers.search")} placeholder={t("careers.searchPlaceholder")} onSearch={setQuery} />
      {departments.length > 1 && (
        <div className="-mb-4">
          <Pills label={t("careers.department")} items={pills} value={department} onChange={setDepartment} />
        </div>
      )}
      <p role="status" className="sr-only">
        {query || department ? t("careers.results", { count: shown.length }) : ""}
      </p>
      {shown.length > 0 ? (
        <ul className="grid gap-4">
          {shown.map((j) => (
            <li key={j.id}>
              <Job job={j} />
            </li>
          ))}
        </ul>
      ) : (
        <div className="glass-panel grid justify-items-start gap-4 p-6 sm:p-8">
          <h2 className="wrap-anywhere">{query ? t("faq.noMatch", { query }) : t("careers.none")}</h2>
          <p>{t("careers.noMatchNote")}</p>
          {department && (
            <button type="button" className="btn-quiet px-6" onClick={() => setDepartment("")}>
              {t("careers.allDepartments")}
            </button>
          )}
        </div>
      )}
    </>
  );
}

function Job({ job }: { job: Career }) {
  const t = useTranslations("careers");
  const f = useFormat();
  const timeZone = useTimeZone();
  return (
    <details className="glass-panel group overflow-hidden">
      <summary className="flex cursor-pointer list-none items-start gap-4 p-5 transition-colors duration-300 hover:bg-zinc-900/[0.04] focus-visible:-outline-offset-4 sm:p-6 dark:hover:bg-white/5 [&::-webkit-details-marker]:hidden">
        <div className="grid min-w-0 flex-1 gap-3">
          <h2 dir="auto" className="wrap-anywhere">
            {job.title}
          </h2>
          <ul className="flex flex-wrap gap-2">
            {[job.department, job.location, t(`type-${job.employment_type}`)].filter(Boolean).map((text) => (
              <li key={text} dir="auto" className="badge max-w-full whitespace-normal wrap-anywhere">
                {text}
              </li>
            ))}
          </ul>
          {job.expires_at && <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("validUntil", { date: f.articleDate(job.expires_at, timeZone) })}</p>}
        </div>
        <ChevronDown className="mt-1 size-5 shrink-0 transition-transform duration-300 group-open:rotate-180" strokeWidth={1.75} aria-hidden />
      </summary>
      <div className="grid gap-5 px-5 pb-6 sm:px-6">
        {job.description && (
          <section className="grid gap-2">
            <h3>{t("description")}</h3>
            <p dir="auto" className="whitespace-pre-line wrap-anywhere">
              {job.description}
            </p>
          </section>
        )}
        <section className="grid gap-2">
          <h3>{t("requirements")}</h3>
          <ul dir="auto" className="grid list-disc gap-1 ps-5">
            {requirementList(job.requirements).map((line, i) => (
              <li key={i} className="wrap-anywhere">
                {line}
              </li>
            ))}
          </ul>
        </section>
        {job.apply_url ? (
          <a href={job.apply_url} {...(job.apply_url.startsWith("mailto:") ? {} : { target: "_blank", rel: "noopener noreferrer" })} aria-label={t("applyFor", { title: job.title })} className="btn justify-self-start">
            {t("apply")}
          </a>
        ) : (
          <p>{t.rich("applyByHelp", { link: (text) => <Link href="/help" className="font-semibold underline underline-offset-4">{text}</Link> })}</p>
        )}
      </div>
    </details>
  );
}
