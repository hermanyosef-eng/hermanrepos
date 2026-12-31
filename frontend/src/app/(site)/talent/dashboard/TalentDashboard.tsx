"use client";

import { Check, CircleDashed, Trash2 } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { cancellable, JobList } from "@/components/JobList";
import { TalentBadge } from "@/components/TalentBadge";
import { api, toApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { TALENT_CATEGORIES, type TalentDetail, type TalentFee, type TalentJob, type TalentPackage } from "@/lib/talent";
import { useSubmit } from "@/lib/useSubmit";

const TABS = ["profile", "packages", "portfolio", "certificates", "jobs"] as const;
type Tab = (typeof TABS)[number];

interface Account {
  name: string;
  is_verified: boolean;
  phone_verified?: boolean;
  kyc_status?: string | null;
}

/** Dipakai /talent/register dan /talent/dashboard: sebelum ada profil, yang tampil syarat dan formulirnya. */
export function TalentDashboard({ initialTab }: { initialTab?: string }) {
  const t = useTranslations("talent");
  const [tab, setTab] = useState<Tab>(TABS.find((x) => x === initialTab) ?? "profile");
  // undefined: sedang dimuat. null: belum punya profil.
  const [talent, setTalent] = useState<TalentDetail | null | undefined>(undefined);
  const [account, setAccount] = useState<Account | null>(null);
  const [message, setMessage] = useState("");
  const { error, busy, run } = useSubmit(setMessage);

  const load = useCallback(async () => {
    setAccount(await api<Account>("/users/me"));
    try {
      setTalent(await api<TalentDetail>("/talent/me"));
    } catch (err) {
      if (toApiError(err).status !== 404) throw err;
      setTalent(null);
    }
  }, []);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- cukup sekali saat halaman dibuka
  useEffect(() => void run(async () => (await load(), "")), [load]);

  /** Setiap perubahan profil dijawab dengan profil terbaru. */
  const change = (path: string, method: "POST" | "PUT" | "PATCH" | "DELETE", body?: unknown) =>
    void run(async () => {
      setMessage("");
      setTalent(await api<TalentDetail>(`/talent${path}`, { method, body }));
      return t("saved");
    });

  if (talent === undefined || !account)
    return (
      <div className="grid gap-3">
        <FormError error={error} />
        {!error && <p role="status">{t("loading")}</p>}
      </div>
    );

  const checks = [
    { done: account.is_verified, label: t("needEmail") },
    { done: !!account.phone_verified, label: t("needPhone") },
    { done: account.kyc_status === "PENDING" || account.kyc_status === "VERIFIED", label: t("needIdentity") },
    { done: !!talent?.photo_url, label: t("needPhoto") },
    { done: !!talent?.packages.length, label: t("needPackage") },
  ];
  const canSubmit = talent && (talent.status === "DRAFT" || talent.status === "REJECTED");

  return (
    <div className="grid grid-cols-1 gap-5">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <h1>{t("dashboard")}</h1>
        {talent && (
          <div className="flex flex-wrap items-center gap-2">
            <span className="badge-info">{t(`status-${talent.status}`)}</span>
            {talent.status === "PUBLISHED" && (
              <Link href={`/talent/${talent.slug}`} className="btn-quiet min-h-11">
                {t("view")}
              </Link>
            )}
            <Link href="/messages" className="btn-quiet min-h-11">
              {t("leads")}
            </Link>
          </div>
        )}
      </header>
      {talent?.rejection_reason && <p dir="auto" className="glass-panel p-4">{talent.rejection_reason}</p>}
      {(!talent || canSubmit) && (
        <section className="glass-panel grid gap-3 p-5">
          <h2>{t("requirements")}</h2>
          <ul className="grid gap-1 sm:grid-cols-2 lg:grid-cols-3">
            {checks.map((c) => (
              <li key={c.label} className="flex items-center gap-2">
                {c.done ? <Check className="size-5 text-brand" strokeWidth={2} aria-label={t("done")} /> : <CircleDashed className="size-5" strokeWidth={1.5} aria-label={t("notDone")} />}
                {c.label}
              </li>
            ))}
          </ul>
          <div className="flex flex-wrap gap-2">
            <Link href="/profile" className="btn-quiet min-h-11">
              {t("verifyAccount")}
            </Link>
            {canSubmit && (
              <button type="button" className="btn min-h-11" disabled={busy || checks.some((c) => !c.done)} onClick={() => change("/me/submit", "POST")}>
                {t("submit")}
              </button>
            )}
          </div>
        </section>
      )}
      <FormError error={error} />
      {message && !error && <p role="status">{message}</p>}
      {talent?.status === "PUBLISHED" && <Badge talent={talent} busy={busy} change={change} />}
      {talent && (
        <div className="flex flex-wrap gap-2">
          {TABS.map((x) => (
            <button key={x} type="button" aria-pressed={tab === x} className={`${tab === x ? "btn" : "btn-quiet"} min-h-11`} onClick={() => setTab(x)}>
              {t(`section-${x}`)}
            </button>
          ))}
        </div>
      )}
      {(!talent || tab === "profile") && <ProfileForm talent={talent} fallbackName={account.name} busy={busy} change={change} />}
      {talent && tab === "packages" && <Packages talent={talent} busy={busy} change={change} />}
      {talent && tab === "portfolio" && <Portfolio talent={talent} busy={busy} change={change} />}
      {talent && tab === "certificates" && <Certificates talent={talent} busy={busy} change={change} />}
      {talent && tab === "jobs" && <Jobs />}
    </div>
  );
}

type Change = (path: string, method: "POST" | "PUT" | "PATCH" | "DELETE", body?: unknown) => void;
interface PartProps {
  busy: boolean;
  change: Change;
}

/** Badge verified: opsional, dibayar dari saldo, berlaku setahun. Perpanjangan dibuka 30 hari sebelum habis. */
function Badge({ talent, busy, change }: PartProps & { talent: TalentDetail }) {
  const t = useTranslations("talent");
  const f = useFormat();
  const [fee, setFee] = useState<TalentFee | null>(null);
  const [due] = useState(() => !talent.verified_until || new Date(talent.verified_until).getTime() < Date.now() + 30 * 86_400_000);
  useEffect(() => void api<TalentFee>("/talent/fee").then(setFee, () => setFee(null)), []);
  return (
    <section className="glass-panel flex flex-wrap items-center justify-between gap-3 p-5">
      <div className="grid gap-1">
        <h2 className="flex items-center gap-2">
          <TalentBadge className="size-6" />
          {t("verified")}
        </h2>
        <p className="text-sm">
          {talent.verified && talent.verified_until ? t("verifiedUntil", { date: talent.verified_until.slice(0, 10) }) : t("badgeIntro")}
        </p>
        {fee && <p className="font-semibold tabular-nums">{t("perYear", { price: f.money(fee.amount, fee.currency) })}</p>}
      </div>
      {fee && (due || !talent.verified) && (
        <div className="flex flex-wrap gap-2">
          <Link href="/my-balance" className="btn-quiet min-h-11">
            {t("topUp")}
          </Link>
          <button type="button" className="btn min-h-11" disabled={busy} onClick={() => change("/verification", "POST", { amount: fee.amount })}>
            {t(talent.verified_until ? "renew" : "buyBadge")}
          </button>
        </div>
      )}
    </section>
  );
}

function upload(change: Change, path: string, file: File | undefined) {
  if (!file) return;
  const form = new FormData();
  form.append("file", file);
  change(path, "POST", form);
}

function ProfileForm({ talent, fallbackName, busy, change }: PartProps & { talent: TalentDetail | null; fallbackName: string }) {
  const t = useTranslations("talent");
  function save(form: FormData) {
    change("/me", "PUT", {
      name: form.get("name"),
      headline: form.get("headline"),
      bio: form.get("bio"),
      categories: form.getAll("categories"),
      cities: String(form.get("cities")).split(",").map((c) => c.trim()).filter(Boolean),
    });
  }
  return (
    <div className="grid gap-4">
      {talent && (
        <section className="glass-panel flex flex-wrap items-center gap-4 p-5">
          {talent.photo_url && <img src={talent.photo_url} alt="" className="size-24 rounded-[24px] object-cover" />}
          <label className="field">
            {t("photo")}
            <input type="file" accept="image/jpeg,image/png,image/webp" disabled={busy} onChange={(e) => upload(change, "/photo", e.target.files?.[0])} />
          </label>
          <label className="field">
            {t("availability")}
            <select value={talent.availability} disabled={busy} className="glass-input" onChange={(e) => change("/me/availability", "PATCH", { availability: e.target.value })}>
              <option value="AVAILABLE">{t("available")}</option>
              <option value="FULL">{t("full")}</option>
            </select>
          </label>
        </section>
      )}
      {/* key: isian mengikuti profil yang baru dimuat. */}
      <form key={talent?.id ?? "new"} action={save} className="glass-panel grid gap-3 p-5 lg:grid-cols-2">
        <label className="field">
          {t("name")}
          <input name="name" required minLength={2} maxLength={80} defaultValue={talent?.name ?? fallbackName} className="glass-input" />
        </label>
        <label className="field">
          {t("headline")}
          <input name="headline" maxLength={120} defaultValue={talent?.headline} className="glass-input" />
        </label>
        <label className="field">
          {t("cities")}
          <input name="cities" required defaultValue={talent?.cities.join(", ")} placeholder={t("citiesHint")} className="glass-input" />
        </label>
        <fieldset className="grid gap-1">
          <legend className="font-semibold">{t("categoriesHint")}</legend>
          <div className="grid grid-cols-2 gap-x-3 sm:grid-cols-4">
            {TALENT_CATEGORIES.map((c) => (
              <label key={c} className="flex min-h-11 items-center gap-2">
                <input type="checkbox" name="categories" value={c} defaultChecked={talent?.categories.includes(c)} />
                {t(`category-${c}`)}
              </label>
            ))}
          </div>
        </fieldset>
        <label className="field lg:col-span-2">
          {t("bio")}
          <textarea name="bio" maxLength={2000} rows={4} defaultValue={talent?.bio} className="glass-input" />
        </label>
        <p className="text-sm text-zinc-600 dark:text-zinc-400 lg:col-span-2">{t("noContactHint")}</p>
        <button className="btn min-h-11 justify-self-start" disabled={busy}>
          {t("save")}
        </button>
      </form>
    </div>
  );
}

function Packages({ talent, busy, change }: PartProps & { talent: TalentDetail }) {
  const t = useTranslations("talent");
  const f = useFormat();
  const full = talent.packages.length >= 3;
  const fields = (p?: TalentPackage) => (
    <form
      key={p ? `${p.id}:${p.title}:${p.price}` : talent.packages.length}
      action={(form) => {
        const body = { title: form.get("title"), description: form.get("description"), price: Number(form.get("price")), duration_hours: Number(form.get("duration_hours")) };
        change(p ? `/packages/${p.id}` : "/packages", p ? "PUT" : "POST", body);
      }}
      className="glass-panel grid gap-3 p-5 lg:grid-cols-4"
    >
      <h2 className="lg:col-span-4">{p ? `${p.title} · ${f.money(p.price, p.currency)}` : t("newPackage")}</h2>
      <label className="field lg:col-span-2">
        {t("packageTitle")}
        <input name="title" required minLength={2} maxLength={80} defaultValue={p?.title} className="glass-input" />
      </label>
      <label className="field">
        {t("price")}
        <input type="number" name="price" required min={1} defaultValue={p?.price} className="glass-input" />
      </label>
      <label className="field">
        {t("duration")}
        <input type="number" name="duration_hours" required min={1} max={72} defaultValue={p?.duration_hours ?? 2} className="glass-input" />
      </label>
      <label className="field lg:col-span-4">
        {t("packageContents")}
        <textarea name="description" maxLength={1000} rows={2} defaultValue={p?.description} className="glass-input" />
      </label>
      <div className="flex flex-wrap gap-2 lg:col-span-4">
        <button className="btn min-h-11" disabled={busy}>
          {t("save")}
        </button>
        {p && (
          <button type="button" className="btn-quiet min-h-11" disabled={busy} onClick={() => change(`/packages/${p.id}`, "DELETE")}>
            {t("remove")}
          </button>
        )}
      </div>
    </form>
  );
  return (
    <div className="grid gap-4">
      <p>{t("packageLimit")}</p>
      {talent.packages.map((p) => fields(p))}
      {!full && fields()}
    </div>
  );
}

function Portfolio({ talent, busy, change }: PartProps & { talent: TalentDetail }) {
  const t = useTranslations("talent");
  return (
    <div className="grid gap-4">
      <div className="glass-panel grid gap-3 p-5 lg:grid-cols-[1fr_2fr] lg:items-end">
        <label className="field">
          {t("addPhoto")}
          <input type="file" accept="image/jpeg,image/png,image/webp" disabled={busy} onChange={(e) => upload(change, "/portfolio/photo", e.target.files?.[0])} />
        </label>
        <form action={(form) => change("/portfolio/link", "POST", Object.fromEntries(form))} className="grid gap-2 sm:grid-cols-[2fr_1fr_auto] sm:items-end">
          <label className="field">
            {t("link")}
            <input type="url" name="url" required placeholder="https://youtu.be/…" className="glass-input" />
          </label>
          <label className="field">
            {t("caption")}
            <input name="caption" maxLength={120} className="glass-input" />
          </label>
          <button className="btn min-h-11" disabled={busy}>
            {t("add")}
          </button>
        </form>
      </div>
      <ul className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        {talent.portfolio.map((item) => (
          <li key={item.id} className="glass-panel grid content-between gap-2 p-3">
            {item.media_type === "IMAGE" ? (
              <img src={item.media_url} alt={item.caption} className="aspect-square w-full rounded-2xl object-cover" />
            ) : (
              <a href={item.media_url} target="_blank" rel="noopener noreferrer" className="text-sm wrap-anywhere underline">
                {item.caption || item.media_url}
              </a>
            )}
            <button type="button" className="btn-quiet min-h-11 gap-2" disabled={busy} onClick={() => change(`/portfolio/${item.id}`, "DELETE")}>
              <Trash2 className="size-5" strokeWidth={1.5} aria-hidden />
              {t("remove")}
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}

function Certificates({ talent, busy, change }: PartProps & { talent: TalentDetail }) {
  const t = useTranslations("talent");
  return (
    <div className="grid gap-4">
      <p className="text-sm">{t("certificateIntro")}</p>
      <form action={(form) => change("/certificates", "POST", form)} className="glass-panel grid gap-3 p-5 lg:grid-cols-4 lg:items-end">
        <label className="field">
          {t("certificateTitle")}
          <input name="title" required minLength={2} maxLength={120} className="glass-input" />
        </label>
        <label className="field">
          {t("issuer")}
          <input name="issuer" required minLength={2} maxLength={120} className="glass-input" />
        </label>
        <label className="field">
          {t("certificateFile")}
          <input type="file" name="file" required accept="image/jpeg,image/png,image/webp" />
        </label>
        <button className="btn min-h-11" disabled={busy}>
          {t("send")}
        </button>
      </form>
      {talent.certificates.length > 0 && (
        <ul className="glass-panel divide-y divide-zinc-900/10 px-5 dark:divide-white/10">
          {talent.certificates.map((c) => (
            <li key={c.id} className="flex flex-wrap items-center gap-3 py-4">
              <div className="grid min-w-0 flex-1 gap-1">
                <p dir="auto" className="font-semibold wrap-anywhere">
                  {c.title} · {c.issuer}
                </p>
                {c.rejection_reason && <p dir="auto" className="text-sm wrap-anywhere">{c.rejection_reason}</p>}
              </div>
              <span className="badge-info">{t(`certificate-${c.status}`)}</span>
              <button type="button" className="btn-quiet min-h-11" disabled={busy} onClick={() => change(`/certificates/${c.id}`, "DELETE")}>
                {t("remove")}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function Jobs() {
  const t = useTranslations("talent");
  const [jobs, setJobs] = useState<TalentJob[] | null>(null);
  const load = useCallback(async () => setJobs(await api<TalentJob[]>("/talent/me/jobs")), []);
  const { error, busy, run } = useSubmit(() => undefined);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- cukup sekali saat tab dibuka
  useEffect(() => void run(async () => (await load(), "")), [load]);
  const act = (path: string, body?: unknown) => () => void run(async () => (await api(path, { method: "PATCH", body }), await load(), ""));
  const today = new Date().toLocaleDateString("en-CA");

  return (
    <div className="grid gap-3">
      <p className="text-sm text-zinc-600 dark:text-zinc-400">{t("payNote")}</p>
      <FormError error={error} />
      {!jobs && !error && <p role="status">{t("loading")}</p>}
      {jobs && (
        <JobList
          jobs={jobs}
          busy={busy}
          actions={(job) => {
            const status = `/talent/me/jobs/${job.id}/status`;
            return [
              ...(job.status === "REQUESTED"
                ? [
                    { label: t("accept"), run: act(status, { status: "CONFIRMED" }) },
                    { label: t("reject"), run: act(status, { status: "REJECTED" }) },
                  ]
                : []),
              ...(job.status === "CONFIRMED" && job.job_date <= today ? [{ label: t("complete"), run: act(status, { status: "COMPLETED" }) }] : []),
              ...(job.status === "CONFIRMED" && cancellable(job) ? [{ label: t("cancel"), run: act(`/jobs/${job.id}/cancel`) }] : []),
            ];
          }}
        />
      )}
    </div>
  );
}
