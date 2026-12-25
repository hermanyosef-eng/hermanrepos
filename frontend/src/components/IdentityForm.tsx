"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api, ApiError } from "@/lib/api";
import { KYC_BADGE } from "@/lib/status";
import type { Kyc } from "@/lib/types";
import { MB } from "@/lib/upload";
import { useSubmit } from "@/lib/useSubmit";
import { useUploads } from "@/lib/useUploads";
import { FormError } from "./FormError";
import { MediaPicker } from "./MediaPicker";

const TYPES = ["image/jpeg", "image/png", "image/webp"];
const ANGLES = ["front", "left", "right"] as const;

// Batasnya sama dengan auth-service, yang tetap memeriksa isi filenya.
function checkPhoto(file: File): ApiError | null {
  if (!TYPES.includes(file.type)) return new ApiError("", 415, [], "KYC_FILE_TYPE");
  return file.size > 10 * MB ? new ApiError("", 413, [], "KYC_FILE_TOO_LARGE") : null;
}

interface Props {
  token: string;
  kyc: Kyc | null;
  onSubmitted: (kyc: Kyc) => void;
}

/** Status verifikasi identitas, atau formulirnya kalau belum dikirim atau ditolak. */
export function IdentityForm({ token, kyc, onSubmitted }: Props) {
  const t = useTranslations("onboarding");
  if (kyc && kyc.status !== "REJECTED") {
    return (
      <div className="grid justify-items-start gap-3">
        <span className={KYC_BADGE[kyc.status]}>{t(`status${kyc.status}`)}</span>
        {kyc.status === "PENDING" && <p>{t("pendingNote")}</p>}
      </div>
    );
  }
  return (
    <div className="grid gap-5">
      {kyc && <p className="rounded-2xl bg-danger/10 p-4 text-rose-800 dark:bg-danger-soft/15 dark:text-rose-200">{t("rejectedNote", { reason: kyc.rejection_reason ?? "" })}</p>}
      <Form token={token} onSubmitted={onSubmitted} />
    </div>
  );
}

type Slot = "ktp" | "selfie" | (typeof ANGLES)[number];

function Form({ token, onSubmitted }: { token: string; onSubmitted: (kyc: Kyc) => void }) {
  const t = useTranslations("onboarding");
  // Nama file di server untuk tiap foto yang selesai diupload.
  const [names, setNames] = useState<Partial<Record<Slot, string>>>({});
  const { error, busy, run } = useSubmit(() => undefined);
  const ready = (["ktp", "selfie", ...ANGLES] as const).every((slot) => names[slot]);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = {
      nik: new FormData(e.currentTarget).get("nik"),
      ktp_image: names.ktp,
      selfie_ktp: names.selfie,
      photo_360: ANGLES.map((a) => names[a]),
    };
    void run(async () => {
      onSubmitted(await api<Kyc>("/kyc/submit", { method: "POST", token, body }));
      return "";
    });
  }

  return (
    <form onSubmit={submit} className="grid grid-cols-1 gap-5">
      <label className="field">
        {t("nik")}
        <input name="nik" required inputMode="numeric" pattern="[0-9]{16}" maxLength={16} title={t("nikHint")} autoComplete="off" dir="ltr" className="glass-input rtl:text-end" />
        <span className="field-hint">{t("nikHint")}</span>
      </label>
      <div className="grid items-start gap-4 md:grid-cols-2">
        <PhotoSlot slot="ktp" label={t("ktpPhoto")} hint={t("ktpHint")} token={token} onName={setNames} />
        <PhotoSlot slot="selfie" label={t("selfie")} hint={t("selfieHint")} token={token} onName={setNames} />
      </div>
      <fieldset>
        <legend className="font-semibold">{t("angles")}</legend>
        <p className="mb-3 text-sm">{t("anglesHint")}</p>
        <div className="grid items-start gap-4 md:grid-cols-3">
          {ANGLES.map((a) => (
            <PhotoSlot key={a} slot={a} label={t(a)} hint={t("photoRule")} token={token} onName={setNames} />
          ))}
        </div>
      </fieldset>
      <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("privacy")}</p>
      <FormError error={error} />
      <button className="btn justify-self-start" disabled={busy || !ready}>
        {t("submitKyc")}
      </button>
    </form>
  );
}

interface SlotProps {
  slot: Slot;
  label: string;
  hint: string;
  token: string;
  onName: (update: (names: Partial<Record<Slot, string>>) => Partial<Record<Slot, string>>) => void;
}

function PhotoSlot({ slot, label, hint, token, onName }: SlotProps) {
  const uploads = useUploads<{ name: string }>("/kyc/files", token, { check: checkPhoto });
  const name = uploads.results[0]?.name;
  useEffect(() => onName((all) => ({ ...all, [slot]: name })), [slot, name, onName]);
  return <MediaPicker label={label} hint={hint} accept={TYPES.join(",")} uploads={uploads} />;
}
