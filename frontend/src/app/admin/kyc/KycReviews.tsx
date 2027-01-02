"use client";

import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useCallback, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { PANE_ITEM, SplitPane } from "@/components/SplitPane";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { KYC_BADGE } from "@/lib/status";
import type { KtpDetails, KycReview, KycStatus } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { useAdminToast } from "../AdminShell";
import { KycPhoto } from "./KycPhoto";

const FILTERS = ["PENDING", "VERIFIED", "REJECTED", ""] as const;
const ANGLES = ["front", "left", "right"] as const;

export function KycReviews() {
  const session = useAdminSession();
  const selected = useSearchParams().get("k");
  return session && <Queue selected={selected} email={session.user.email} superadmin={session.user.role === "superadmin"} />;
}

function Queue({ selected, email, superadmin }: { selected: string | null; email: string; superadmin: boolean }) {
  const t = useTranslations("kyc");
  const common = useTranslations("common");
  const status = useTranslations("onboarding");
  const roles = useTranslations("roles");
  const f = useFormat();
  const toast = useAdminToast();
  const [filter, setFilter] = useState<KycStatus | "">("PENDING");
  // Semua status dimuat sekaligus, jadi pengajuan yang baru diputuskan tetap terbuka walaupun filternya berbeda.
  const [list, setList] = useState<KycReview[] | null>(null);
  const load = useCallback(async () => setList(await api<KycReview[]>("/admin/kyc")), []);
  const { error, send } = useAdminActions(load);
  const shown = list?.filter((k) => !filter || k.status === filter);
  const open = list?.find((k) => k.id === selected);

  async function decide(k: KycReview, body: { status: KycStatus; reason?: string }) {
    const ok =
      body.status === "VERIFIED"
        ? await send("POST", `/admin/verifications/${k.id}/approve`)
        : await send("POST", `/admin/verifications/${k.id}/reject`, { reason: body.reason });
    if (ok) toast(t(body.status === "VERIFIED" ? "approved" : "rejected"));
  }

  return (
    <div className="grid gap-5">
      <div role="group" aria-label={t("filter")} className="flex flex-wrap gap-2">
        {FILTERS.map((value) => (
          <button
            key={value}
            type="button"
            aria-pressed={filter === value}
            onClick={() => setFilter(value)}
            className="glass-pill px-4 py-2 font-semibold transition-all duration-300 active:scale-[0.98] aria-pressed:bg-brand aria-pressed:text-on-brand"
          >
            {value ? status(`status${value}`) : common("all")}
          </button>
        ))}
      </div>
      <FormError error={error} />
      <SplitPane
        showDetail={!!open}
        list={
          <>
            {!shown && !error && <p className="p-4">{status("loading")}</p>}
            {shown?.length === 0 && <p className="p-4 text-zinc-500 dark:text-zinc-400">{t(filter === "PENDING" ? "empty" : "emptyFilter")}</p>}
            <ul aria-label={t("list")} className="grid grid-cols-1 gap-1">
              {shown?.map((k) => (
                <li key={k.id}>
                  <Link href={`/admin/verifications?k=${k.id}`} aria-current={k.id === selected} className={PANE_ITEM}>
                    <span className="flex items-baseline justify-between gap-3">
                      <span className="truncate font-semibold" dir="auto">
                        {k.user_name}
                      </span>
                      <time className="shrink-0 text-xs text-zinc-500 dark:text-zinc-400" dateTime={k.submitted_at}>
                        {f.shortTime(k.submitted_at)}
                      </time>
                    </span>
                    <span className="flex items-center justify-between gap-3 text-sm text-zinc-500 dark:text-zinc-400">
                      <span className="min-w-0">
                        <span className="block">{roles(k.user_role)}</span>
                        <DocumentLabel k={k} />
                      </span>
                      <span className={KYC_BADGE[k.status]}>{status(`status${k.status}`)}</span>
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </>
        }
        detail={
          open ? <Detail key={open.id + open.status} k={open} email={email} superadmin={superadmin} onDecide={(body) => decide(open, body)} /> : <p className="m-auto p-6 text-zinc-500 dark:text-zinc-400">{t("pick")}</p>
        }
      />
    </div>
  );
}

/** Negara dan jenis dokumen yang diperiksa. */
function DocumentLabel({ k }: { k: KycReview }) {
  const t = useTranslations("onboarding");
  const regions = new Intl.DisplayNames([useLocale()], { type: "region" });
  return (
    <span className="mt-1 inline-flex items-center gap-2 text-sm">
      <span className="badge-info px-2 py-0.5 text-xs" title={regions.of(k.country)}>
        {k.country}
      </span>
      {t(`document.${k.document_type}`)}
    </span>
  );
}

function Detail({ k, email, superadmin, onDecide }: { k: KycReview; email: string; superadmin: boolean; onDecide: (body: { status: KycStatus; reason?: string }) => Promise<void> }) {
  const t = useTranslations("kyc");
  const common = useTranslations("common");
  const labels = useTranslations("onboarding");
  const f = useFormat();
  const document = labels(`document.${k.document_type}`);
  const [rejecting, setRejecting] = useState(false);
  const [viewing, setViewing] = useState(false);
  const [busy, setBusy] = useState(false);

  async function decide(body: { status: KycStatus; reason?: string }) {
    setBusy(true);
    await onDecide(body);
    setBusy(false);
  }
  function reject(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    void decide({ status: "REJECTED", reason: String(new FormData(e.currentTarget).get("reason")) });
  }

  return (
    <div className="grid content-start gap-5 overflow-y-auto p-4 sm:p-6">
      <div className="flex flex-wrap items-start gap-3">
        <Link href="/admin/verifications" aria-label={common("back")} className="grid size-10 shrink-0 place-items-center rounded-full hover:bg-zinc-900/[0.07] lg:hidden dark:hover:bg-white/10">
          <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
        </Link>
        <div className="min-w-0 flex-1 basis-48">
          <h2 className="wrap-anywhere" dir="auto">
            {k.user_name}
          </h2>
          <p className="text-sm wrap-anywhere text-zinc-600 dark:text-zinc-300">
            <bdi dir="ltr">{k.user_email}</bdi>
          </p>
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("submitted", { time: f.shortTime(k.submitted_at) })}</p>
        </div>
        <span className={KYC_BADGE[k.status]}>{labels(`status${k.status}`)}</span>
      </div>
      <p>
        <span className="mb-3 block">
          <DocumentLabel k={k} />
        </span>
        <span className="field-label block">{k.document_type === "KTP" ? labels("nik") : labels("numberOf", { document })}</span>
        <bdi className="text-xl font-semibold tracking-[0.08em]" dir="ltr">
          {k.id_number}
        </bdi>
      </p>
      {/* Isian pengirim, untuk dicocokkan dengan foto dokumennya. */}
      <dl className="grid gap-3 sm:grid-cols-2">
        {Object.entries({ legalName: k.full_name, address: k.address, ...k.details })
          .filter(([, value]) => value)
          .map(([key, value]) => (
            <div key={key}>
              <dt className="field-label">{key === "legalName" || key === "address" ? labels(key) : labels(`ktp.${key as keyof KtpDetails}`)}</dt>
              <dd dir="auto">{key === "gender" ? labels(value === "M" ? "ktp.male" : "ktp.female") : value}</dd>
            </div>
          ))}
      </dl>
      {k.file_deleted_at ? (
        <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("fileDeleted", { time: f.shortTime(k.file_deleted_at) })}</p>
      ) : k.status !== "PENDING" ? (
        <Archive k={k} email={email} superadmin={superadmin} />
      ) : (
        <div>
          <button type="button" className="btn-quiet px-6" onClick={() => setViewing(true)}>
            {t("viewDocuments")}
          </button>
        </div>
      )}
      {viewing && <Documents k={k} email={email} onClose={() => setViewing(false)} />}
      {k.rejection_reason && (
        <p>
          <span className="field-label block">{t("reason")}</span>
          <bdi>{k.rejection_reason}</bdi>
        </p>
      )}
      {k.status === "PENDING" &&
        (rejecting ? (
          <form onSubmit={reject} className="grid gap-3">
            <label className="field">
              {t("reason")}
              <textarea name="reason" required minLength={5} maxLength={500} rows={3} autoFocus dir="auto" className="glass-input" />
              <span className="field-hint">{t("reasonHint")}</span>
            </label>
            <div className="flex flex-wrap gap-3">
              <button className="btn-danger" disabled={busy}>
                {t("reject")}
              </button>
              <button type="button" className="btn-quiet px-6" onClick={() => setRejecting(false)}>
                {common("cancel")}
              </button>
            </div>
          </form>
        ) : (
          <div className="flex flex-wrap gap-3">
            <button type="button" className="btn" disabled={busy} onClick={() => void decide({ status: "VERIFIED" })}>
              {t("approve")}
            </button>
            <button type="button" className="btn-quiet px-6 text-danger dark:text-danger-soft" onClick={() => setRejecting(true)}>
              {t("reject")}
            </button>
          </div>
        ))}
    </div>
  );
}

/** Identitas yang sudah diputuskan diarsipkan: hanya superadmin yang membukanya, untuk penyidikan polisi, dan tercatat. */
function Archive({ k, email, superadmin }: { k: KycReview; email: string; superadmin: boolean }) {
  const t = useTranslations("kyc");
  const [asking, setAsking] = useState(false);
  const [archive, setArchive] = useState<{ case_number: string; reason: string }>();

  function open(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    setAsking(false);
    setArchive({ case_number: String(form.get("case_number")).trim(), reason: String(form.get("reason")).trim() });
  }

  return (
    <div className="grid justify-items-start gap-3">
      <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("archived")}</p>
      {superadmin && !asking && (
        <button type="button" className="btn-quiet px-6" onClick={() => setAsking(true)}>
          {t("openArchive")}
        </button>
      )}
      {asking && (
        <form onSubmit={open} className="grid w-full gap-3">
          <label className="field">
            {t("caseNumber")}
            <input name="case_number" required minLength={3} maxLength={100} dir="auto" className="glass-input" />
          </label>
          <label className="field">
            {t("archiveReason")}
            <textarea name="reason" required minLength={10} maxLength={500} rows={3} dir="auto" className="glass-input" />
          </label>
          <button className="btn justify-self-start">{t("openArchive")}</button>
        </form>
      )}
      {archive && <Documents k={k} email={email} archive={archive} onClose={() => setArchive(undefined)} />}
    </div>
  );
}

/** Foto baru diambil saat jendela dibuka (tiap pembukaan dicatat server), dan dibuang dari memori saat ditutup. */
function Documents({ k, email, archive, onClose }: { k: KycReview; email: string; archive?: { case_number: string; reason: string }; onClose: () => void }) {
  const t = useTranslations("kyc");
  const common = useTranslations("common");
  const labels = useTranslations("onboarding");
  const document = labels(`document.${k.document_type}`);
  const watermark = `FOR LOCKINSPACE VERIFICATION ONLY • ${email} • ${new Date().toLocaleDateString("en-CA")}`;
  const file = (part: string) =>
    archive
      ? { path: `/admin/verifications/${k.id}/archive-file`, body: JSON.stringify({ part, ...archive }) }
      : { path: `/admin/verifications/${k.id}/ktp-file?part=${part}` };
  return (
    <Modal title={t("documents")} onClose={onClose} wide>
      <div className="grid gap-4 sm:grid-cols-2">
        <KycPhoto {...file("ktp")} label={labels("photoOf", { document })} watermark={watermark} />
        <KycPhoto {...file("selfie")} label={labels("selfieWith", { document })} watermark={watermark} />
      </div>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        {ANGLES.map((angle) => (
          <KycPhoto key={angle} {...file(angle)} label={labels(angle)} watermark={watermark} />
        ))}
      </div>
      <div>
        <button type="button" className="btn-quiet px-6" onClick={onClose}>
          {common("close")}
        </button>
      </div>
    </Modal>
  );
}
