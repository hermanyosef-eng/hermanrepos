"use client";

import { Check } from "lucide-react";
import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import type { Country } from "@/lib/address";
import { api, ApiError, patchSessionUser } from "@/lib/api";
import { normalizePhone, phoneCountry } from "@/lib/phone";
import type { Profile } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { CountrySelect } from "./CountrySelect";
import { FormError } from "./FormError";
import { PhoneInput } from "./PhoneInput";
import { useCountry, usePhoneLabel, useRegionConfig } from "./RegionConfig";

interface Props {
  profile: Profile;
  /** Negara akun tidak bisa diganti lagi setelah identitas dikirim atau mode space owner aktif. */
  countryLocked: boolean;
  onChanged: (p: Profile) => void;
}

/** Verifikasi email dan nomor telepon dengan kode 6 digit. */
export function ContactVerification({ profile, countryLocked, onChanged }: Props) {
  const t = useTranslations();
  const [editing, setEditing] = useState(false);
  const { countries } = useRegionConfig();
  const phoneLabel = usePhoneLabel();
  const [country, setCountry] = useState<Country>(profile.registered_country ?? phoneCountry(countries, profile.phone ?? "") ?? countries[0].code);
  const { phone: format } = useCountry(country);
  const { error, busy, run } = useSubmit(() => setEditing(false));

  function verified(p: Profile) {
    patchSessionUser({ is_verified: p.is_verified, phone_verified: p.phone_verified });
    onChanged(p);
  }

  // Nomor lama hanya ditawarkan lagi kalau memang milik negara yang dipilih.
  const savedPhone = profile.phone && normalizePhone(format, profile.phone) && phoneCountry(countries, profile.phone) === country ? profile.phone : "";

  function savePhone(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = { ...Object.fromEntries(new FormData(e.currentTarget)), registered_country: country };
    void run(async () => {
      onChanged(await api<Profile>("/users/me", { method: "PATCH", body }));
      return "";
    });
  }

  return (
    <div className="grid gap-6">
      <Contact label={t("common.email")} value={profile.email} verified={profile.is_verified}>
        <OtpForm channel="email" target={profile.email} onVerified={verified} />
      </Contact>
      {profile.phone && !editing ? (
        <Contact
          label={phoneLabel}
          value={profile.phone}
          verified={profile.phone_verified}
          action={
            !(profile.phone_verified && countryLocked) && (
              <button type="button" className="text-sm underline underline-offset-4" onClick={() => setEditing(true)}>
                {t("onboarding.changePhone")}
              </button>
            )
          }
        >
          <OtpForm key={profile.phone} channel="whatsapp" target={profile.phone} onVerified={verified} />
        </Contact>
      ) : (
        <form onSubmit={savePhone} className="grid gap-3">
          <CountrySelect label={t("auth.country")} value={country} onChange={countryLocked && profile.registered_country ? undefined : setCountry}>
            <span className="field-hint">{t("auth.countryHint")}</span>
          </CountrySelect>
          <div className="flex flex-wrap items-end gap-3">
            <PhoneInput key={country} label={phoneLabel} country={country} defaultValue={savedPhone} required className="min-w-0 flex-1 basis-56" />
            <button className="btn-quiet px-6 py-3" disabled={busy}>
              {t("onboarding.savePhone")}
            </button>
          </div>
          <FormError error={error} />
        </form>
      )}
    </div>
  );
}

function Contact({ label, value, verified, action, children }: { label: string; value: string; verified: boolean; action?: ReactNode; children: ReactNode }) {
  const t = useTranslations("onboarding");
  return (
    <div className="grid gap-3">
      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
        <p className="min-w-0">
          <span className="field-label block">{label}</span>
          <bdi className="font-semibold wrap-anywhere" dir="ltr">
            {value}
          </bdi>
        </p>
        {verified ? (
          <span className="flex items-center gap-1.5 font-semibold text-emerald-800 dark:text-emerald-300">
            <Check className="size-4" strokeWidth={1.75} aria-hidden />
            {t("confirmed")}
          </span>
        ) : null}
        {action}
      </div>
      {!verified && children}
    </div>
  );
}

/** Detik yang tersisa sampai waktu tertentu. */
function useCountdown(until: number): number {
  const [left, setLeft] = useState(0);
  useEffect(() => {
    const tick = () => setLeft(Math.max(0, Math.ceil((until - Date.now()) / 1000)));
    tick();
    const timer = setInterval(tick, 1000);
    return () => clearInterval(timer);
  }, [until]);
  return left;
}

const RESEND_SECONDS = 60; // Sama dengan OTPCooldown di auth-service.

interface OtpProps {
  /** "whatsapp" berarti nomor telepon; backend yang memilih WhatsApp atau SMS. */
  channel: "email" | "whatsapp";
  target: string;
  onVerified: (p: Profile) => void;
}

function OtpForm({ channel, target, onVerified }: OtpProps) {
  const t = useTranslations("onboarding");
  const [sent, setSent] = useState(false);
  const [until, setUntil] = useState(0);
  const left = useCountdown(until);
  const { error, busy, run } = useSubmit(() => undefined);

  function send() {
    void run(async () => {
      let wait = RESEND_SECONDS;
      try {
        wait = (await api<{ resend_in: number }>("/auth/otp/send", { method: "POST", body: { channel } })).resend_in;
      } catch (err) {
        // Kode yang dikirim sebelum halaman dimuat ulang masih berlaku, jadi isiannya tetap dibuka.
        if (!(err instanceof ApiError) || err.code !== "OTP_TOO_SOON") throw err;
        setSent(true);
        setUntil(Date.now() + wait * 1000);
        throw err;
      }
      setSent(true);
      setUntil(Date.now() + wait * 1000);
      return "";
    });
  }

  function verify(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const code = String(new FormData(e.currentTarget).get("code"));
    void run(async () => {
      onVerified(await api<Profile>("/auth/otp/verify", { method: "POST", body: { channel, code } }));
      return "";
    });
  }

  if (!sent) {
    return (
      <div className="grid gap-3">
        <button type="button" className="btn-quiet justify-self-start px-6" disabled={busy} onClick={send}>
          {t("sendCode")}
        </button>
        <FormError error={error} />
      </div>
    );
  }
  return (
    <form onSubmit={verify} className="grid gap-3">
      <p role="status">{t.rich("codeSent", { target: () => <bdi dir="ltr">{target}</bdi> })}</p>
      <div className="flex flex-wrap items-end gap-3">
        <label className="field">
          {t("code")}
          <input
            name="code"
            required
            inputMode="numeric"
            pattern="[0-9]{6}"
            maxLength={6}
            autoComplete="one-time-code"
            autoFocus
            dir="ltr"
            className="glass-input w-44 text-center text-xl font-semibold tracking-[0.3em]"
          />
        </label>
        <button className="btn" disabled={busy}>
          {t("verify")}
        </button>
        <button type="button" className="btn-quiet px-5 py-3" disabled={busy || left > 0} onClick={send}>
          {left > 0 ? t("resendIn", { seconds: left }) : t("resend")}
        </button>
      </div>
      <FormError error={error} />
    </form>
  );
}
