"use client";

import { useTranslations } from "next-intl";
import { useRegionConfig } from "./RegionConfig";

/** Jawaban backend setelah kode dikirim. */
export interface Challenge {
  challenge_id: string;
  expires_in: number;
}

/** Jalur pengiriman kode. Hanya muncul kalau deployment ini punya jalur nomor telepon. */
export function ChannelField() {
  const t = useTranslations("code");
  const phone = useRegionConfig().phone_otp_channel;
  if (!phone) return null;
  return (
    <label className="field">
      {t("channel")}
      <select name="channel" defaultValue="email" className="glass-input">
        <option value="email">{t("byEmail")}</option>
        <option value="whatsapp">{phone === "sms" ? "SMS" : "WhatsApp"}</option>
      </select>
      <span className="field-hint">{t("phoneHint")}</span>
    </label>
  );
}

export function CodeField() {
  const t = useTranslations("code");
  return (
    <label className="field">
      {t("code")}
      <input name="code" required inputMode="numeric" autoComplete="one-time-code" pattern="[0-9]{6}" maxLength={6} className="glass-input" />
      <span className="field-hint">{t("sent")}</span>
    </label>
  );
}
