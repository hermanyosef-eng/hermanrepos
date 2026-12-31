"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { KycPhoto } from "@/app/admin/kyc/KycPhoto";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { TalentBadge } from "@/components/TalentBadge";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { TalentDetail, TalentFee, TalentStatus } from "@/lib/talent";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";

type Row = TalentDetail & { full_name: string; email: string; kyc_status: string | null };

export function TalentsAdmin() {
  const session = useAdminSession();
  return session && <Content />;
}

function Content() {
  const t = useTranslations("talent");
  const f = useFormat();
  const [rows, setRows] = useState<Row[] | null>(null);
  const [fees, setFees] = useState<TalentFee[]>([]);
  // Yang sedang ditolak atau disembunyikan, menunggu alasannya.
  const [asking, setAsking] = useState<{ title: string; save: (reason: string) => void } | null>(null);
  const load = useCallback(async () => {
    setFees(await api<TalentFee[]>("/admin/talents/fees"));
    setRows(await api<Row[]>("/admin/talents"));
  }, []);
  const { error, run } = useAdminActions(load);

  const set = (row: Row, status: TalentStatus, reason = "") => void run(() => api(`/admin/talents/${row.id}/status`, { method: "PATCH", body: { status, reason } }));

  const decide = (id: string, status: "APPROVED" | "REJECTED", reason = "") => void run(() => api(`/admin/talents/certificates/${id}/status`, { method: "PATCH", body: { status, reason } }));
  const ask = (row: Row, status: TalentStatus) => setAsking({ title: `${t(status === "REJECTED" ? "reject" : "hide")}: ${row.name}`, save: (reason) => set(row, status, reason) });

  return (
    <div className="grid grid-cols-1 gap-5">
      <FormError error={error} />
      {!rows && !error && <p role="status">{t("loading")}</p>}
      {fees.length > 0 && (
        <section className="glass-panel grid gap-3 p-5">
          <h2>{t("feeTitle")}</h2>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {fees.map((fee) => (
              <form
                key={`${fee.currency}:${fee.amount}`}
                action={(form) => void run(() => api("/admin/talents/fees", { method: "PUT", body: { currency: fee.currency, amount: Number(form.get("amount")) } }))}
                className="flex items-end gap-2"
              >
                <label className="field min-w-0 flex-1">
                  {fee.currency} ({fee.min.toLocaleString()}–{fee.max.toLocaleString()})
                  <input type="number" name="amount" required min={fee.min} max={fee.max} defaultValue={fee.amount} className="glass-input" />
                </label>
                <button className="btn-quiet min-h-11">{t("save")}</button>
              </form>
            ))}
          </div>
        </section>
      )}
      {rows?.length === 0 && <p role="status" className="glass-panel p-6">{t("noProfiles")}</p>}
      {!!rows?.length && (
        <ul className="glass-panel divide-y divide-zinc-900/10 px-5 dark:divide-white/10">
          {rows.map((row) => (
            <li key={row.id} className="flex flex-col gap-3 py-4 md:flex-row md:items-start">
              {row.photo_url && <img src={row.photo_url} alt="" className="size-16 rounded-2xl object-cover" />}
              <details className="min-w-0 flex-1">
                <summary className="cursor-pointer">
                  <span dir="auto" className="font-semibold">{row.name}</span> {row.verified && <TalentBadge />} · {row.full_name} · <span dir="ltr">{row.email}</span>
                </summary>
                <div className="mt-2 grid gap-2 text-sm wrap-anywhere">
                  <p dir="auto">{row.headline}</p>
                  <p dir="auto" className="whitespace-pre-line">{row.bio}</p>
                  <p>{row.categories.map((c) => t(`category-${c}`)).join(", ")} · {row.cities.join(", ")}</p>
                  <ul className="list-disc ps-5">
                    {row.packages.map((p) => (
                      <li key={p.id}>
                        {p.title}: {f.money(p.price, p.currency)}, {t("hours", { count: p.duration_hours })}. {p.description}
                      </li>
                    ))}
                  </ul>
                  <ul className="flex flex-wrap gap-2">
                    {row.portfolio.map((item) => (
                      <li key={item.id}>
                        <a href={item.media_url} target="_blank" rel="noopener noreferrer" className="underline">
                          {item.media_type === "IMAGE" ? <img src={item.media_url} alt={item.caption} className="size-20 rounded-xl object-cover" /> : item.media_url}
                        </a>
                      </li>
                    ))}
                  </ul>
                </div>
              </details>
              {row.certificates.length > 0 && (
                <ul className="grid gap-3 md:w-72">
                  {row.certificates.map((c) => (
                    <li key={c.id} className="grid gap-2 text-sm">
                      {c.has_file ? <KycPhoto path={`/talent-certificates/${c.id}/file`} label={`${c.title} · ${c.issuer}`} /> : <p dir="auto" className="font-semibold">{c.title} · {c.issuer}</p>}
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="badge-info">{t(`certificate-${c.status}`)}</span>
                        {c.status === "PENDING" && (
                          <button type="button" className="btn min-h-11" onClick={() => decide(c.id, "APPROVED")}>
                            {t("approve")}
                          </button>
                        )}
                        {c.status !== "REJECTED" && (
                          <button type="button" className="btn-quiet min-h-11" onClick={() => setAsking({ title: `${t("reject")}: ${c.title}`, save: (reason) => decide(c.id, "REJECTED", reason) })}>
                            {t("reject")}
                          </button>
                        )}
                      </div>
                    </li>
                  ))}
                </ul>
              )}
              <div className="flex flex-wrap items-center gap-2">
                <span className="badge-info">{t(`status-${row.status}`)}</span>
                {row.kyc_status !== "VERIFIED" && <span className="badge-info">{t("identityUnverified")}</span>}
                {(row.status === "PENDING" || row.status === "HIDDEN") && (
                  <button type="button" className="btn min-h-11" disabled={row.kyc_status !== "VERIFIED"} onClick={() => set(row, "PUBLISHED")}>
                    {t("publish")}
                  </button>
                )}
                {row.status === "PENDING" && (
                  <button type="button" className="btn-quiet min-h-11" onClick={() => ask(row, "REJECTED")}>
                    {t("reject")}
                  </button>
                )}
                {row.status === "PUBLISHED" && (
                  <button type="button" className="btn-quiet min-h-11" onClick={() => ask(row, "HIDDEN")}>
                    {t("hide")}
                  </button>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
      <Reviews />
      {asking && (
        <Modal title={asking.title} onClose={() => setAsking(null)}>
          <form
            action={(form) => {
              asking.save(String(form.get("reason")));
              setAsking(null);
            }}
            className="grid gap-3"
          >
            <label className="field">
              {t("reason")}
              <textarea name="reason" required maxLength={500} rows={3} className="glass-input" />
            </label>
            <button className="btn min-h-11">{t("send")}</button>
          </form>
        </Modal>
      )}
    </div>
  );
}

interface Review {
  id: string;
  talent_name: string;
  talent_slug: string;
  customer: string;
  rating: number;
  comment: string;
  hidden: boolean;
  hidden_reason: string;
}

/** Moderasi ulasan: yang disembunyikan tidak tampil di profil dan poinnya tidak dihitung. */
function Reviews() {
  const t = useTranslations("talent");
  const [reviews, setReviews] = useState<Review[]>([]);
  const [asking, setAsking] = useState<Review | null>(null);
  const load = useCallback(async () => setReviews(await api<Review[]>("/admin/talents/reviews")), []);
  const { error, run } = useAdminActions(load);
  const moderate = (review: Review, status: "HIDDEN" | "VISIBLE", reason = "") => void run(() => api(`/admin/talents/reviews/${review.id}/status`, { method: "PATCH", body: { status, reason } }));

  return (
    <section className="grid gap-3">
      <h2>{t("moderateReviews")}</h2>
      <FormError error={error} />
      {reviews.length === 0 && <p className="glass-panel p-5">{t("noReviews")}</p>}
      {reviews.length > 0 && (
        <ul className="glass-panel divide-y divide-zinc-900/10 px-5 dark:divide-white/10">
          {reviews.map((r) => (
            <li key={r.id} className="flex flex-wrap items-center gap-3 py-4">
              <div className="grid min-w-0 flex-1 gap-1">
                <p dir="auto" className="font-semibold wrap-anywhere">
                  {r.talent_name} · {r.customer} · {r.rating}/5
                </p>
                <p dir="auto" className="text-sm wrap-anywhere">{r.comment}</p>
                {r.hidden && (
                  <p dir="auto" className="text-sm wrap-anywhere">
                    <span className="badge-info">{t("reviewHidden")}</span> {r.hidden_reason}
                  </p>
                )}
              </div>
              <button type="button" className="btn-quiet min-h-11" onClick={() => (r.hidden ? moderate(r, "VISIBLE") : setAsking(r))}>
                {t(r.hidden ? "showReview" : "hide")}
              </button>
            </li>
          ))}
        </ul>
      )}
      {asking && (
        <Modal title={`${t("hide")}: ${asking.customer}`} onClose={() => setAsking(null)}>
          <form
            className="grid gap-3"
            action={(form) => {
              moderate(asking, "HIDDEN", String(form.get("reason")));
              setAsking(null);
            }}
          >
            <label className="field">
              {t("reason")}
              <textarea name="reason" required maxLength={500} rows={3} className="glass-input" />
            </label>
            <button className="btn min-h-11">{t("hide")}</button>
          </form>
        </Modal>
      )}
    </section>
  );
}
