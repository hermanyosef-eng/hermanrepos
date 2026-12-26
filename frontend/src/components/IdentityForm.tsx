"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import type { Country } from "@/lib/address";
import { api, ApiError } from "@/lib/api";
import { numberPattern, optionLabel } from "@/lib/identityDocs";
import { KYC_BADGE } from "@/lib/status";
import { phoneCountry } from "@/lib/phone";
import { countryConfig } from "@/lib/region-config";
import type { DocumentType, Kyc, Profile } from "@/lib/types";
import { MB } from "@/lib/upload";
import { useSubmit } from "@/lib/useSubmit";
import { useUploads } from "@/lib/useUploads";
import { CountrySelect } from "./CountrySelect";
import { FormError } from "./FormError";
import { MediaPicker } from "./MediaPicker";
import { PhoneInput } from "./PhoneInput";
import { useRegionConfig } from "./RegionConfig";

const TYPES = ["image/jpeg", "image/png", "image/webp"];
const ANGLES = ["front", "left", "right"] as const;

// Batasnya sama dengan auth-service, yang tetap memeriksa isi filenya.
function checkPhoto(file: File): ApiError | null {
  if (!TYPES.includes(file.type)) return new ApiError("", 415, [], "KYC_FILE_TYPE");
  return file.size > 10 * MB ? new ApiError("", 413, [], "KYC_FILE_TOO_LARGE") : null;
}

interface Props {
  kyc: Kyc | null;
  account: Pick<Profile, "registered_country" | "phone">;
  onSubmitted: (kyc: Kyc) => void;
}

/** Status verifikasi identitas, atau formulirnya kalau belum dikirim atau ditolak. */
export function IdentityForm({ kyc, account, onSubmitted }: Props) {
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
      <Form account={account} onSubmitted={onSubmitted} />
    </div>
  );
}

type Slot = "document" | "selfie" | (typeof ANGLES)[number];

function Form({ account, onSubmitted }: Omit<Props, "kyc">) {
  const t = useTranslations("onboarding");
  // Nama file di server untuk tiap foto yang selesai diupload.
  const [names, setNames] = useState<Partial<Record<Slot, string>>>({});
  const { error, busy, run } = useSubmit(() => undefined);
  const region = useRegionConfig();
  // Dokumen harus dari negara akun. Akun lama yang belum punya negara memakai negara nomor teleponnya.
  const locked = account.registered_country ?? phoneCountry(region.countries, account.phone ?? "");
  const [country, setCountry] = useState<Country>(locked ?? region.country);
  const documents = countryConfig(region, country).kyc_documents;
  const [type, setType] = useState<DocumentType>(documents[0].type);
  const format = documents.find((d) => d.type === type) ?? documents[0];
  const document = t(`document.${type}`);
  const hint = t(format.digits ? "hintDigits" : format.min === format.max ? "hintExact" : "hintRange", { min: format.min, max: format.max });
  // Nomor dan foto dokumen sebelumnya tidak ikut terbawa ke dokumen yang lain.
  const chosen = `${country}-${type}`;
  const ready = (["document", "selfie", ...ANGLES] as const).every((slot) => names[slot]);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    const body = {
      country,
      phone: data.get("phone") ?? undefined,
      document_type: type,
      id_number: data.get("id_number"),
      id_document: names.document,
      selfie_with_id: names.selfie,
      photo_360: ANGLES.map((a) => names[a]),
    };
    void run(async () => {
      onSubmitted(await api<Kyc>("/kyc/submit", { method: "POST", body }));
      return "";
    });
  }

  return (
    <form onSubmit={submit} className="grid grid-cols-1 gap-5">
      <div className="grid gap-4 md:grid-cols-2">
        <CountrySelect
          label={t("country")}
          value={country}
          onChange={
            locked
              ? undefined
              : (next) => {
                  setCountry(next);
                  setType(countryConfig(region, next).kyc_documents[0].type);
                }
          }
        >
          {locked && <span className="field-hint">{t("countryLocked")}</span>}
        </CountrySelect>
        <label className="field">
          {t("documentType")}
          <select value={type} onChange={(e) => setType((documents.find((d) => d.type === e.target.value) ?? documents[0]).type)} className="glass-input">
            {documents.map((d) => (
              <option key={d.type} value={d.type}>
                {t(optionLabel(country, d.type))}
              </option>
            ))}
          </select>
        </label>
      </div>
      {!account.phone && <PhoneInput label={t("phone")} country={country} required />}
      <label className="field">
        {type === "KTP" ? t("nik") : t("numberOf", { document })}
        <input
          key={chosen}
          name="id_number"
          required
          inputMode={format.digits ? "numeric" : "text"}
          pattern={numberPattern(format)}
          maxLength={format.max}
          title={hint}
          placeholder={format.example}
          autoCapitalize="characters"
          autoComplete="off"
          dir="ltr"
          className="glass-input rtl:text-end"
        />
        <span className="field-hint">{hint}</span>
      </label>
      <div className="grid items-start gap-4 md:grid-cols-2">
        <PhotoSlot key={`document-${chosen}`} slot="document" label={t("photoOf", { document })} hint={t("documentHint")} onName={setNames} />
        <PhotoSlot key={`selfie-${chosen}`} slot="selfie" label={t("selfieWith", { document })} hint={t("selfieHint")} onName={setNames} />
      </div>
      <fieldset>
        <legend className="font-semibold">{t("angles")}</legend>
        <p className="mb-3 text-sm">{t("anglesHint")}</p>
        <div className="grid items-start gap-4 md:grid-cols-3">
          {ANGLES.map((a) => (
            <PhotoSlot key={a} slot={a} label={t(a)} hint={t("photoRule")} onName={setNames} />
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
  onName: (update: (names: Partial<Record<Slot, string>>) => Partial<Record<Slot, string>>) => void;
}

function PhotoSlot({ slot, label, hint, onName }: SlotProps) {
  const uploads = useUploads<{ name: string }>("/kyc/files", { check: checkPhoto });
  const name = uploads.results[0]?.name;
  useEffect(() => onName((all) => ({ ...all, [slot]: name })), [slot, name, onName]);
  return <MediaPicker label={label} hint={hint} accept={TYPES.join(",")} uploads={uploads} />;
}
