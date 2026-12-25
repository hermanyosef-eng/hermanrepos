"use client";

import { useState, type FormEvent, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { api, ApiError, setSession, toApiError } from "@/lib/api";
import type { Session } from "@/lib/types";
import { FormError } from "./FormError";
import { Success } from "./Success";

interface Props {
  token: string;
  /** Pengganti judul bawaan. */
  heading?: ReactNode;
  onChanged?: () => void;
}

export function PasswordForm({ token, heading, onChanged }: Props) {
  const t = useTranslations("profile");
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const { confirm_password, ...body } = Object.fromEntries(new FormData(form));
    setError(null);
    setDone(null);
    if (confirm_password !== body.new_password) {
      setError(new ApiError(t("mismatch"), 422));
      return;
    }
    setBusy(true);
    try {
      // Sesi lama tidak bisa diperpanjang lagi, jadi browser ini langsung memakai sesi yang baru.
      setSession(await api<Session>("/users/me/password", { method: "PATCH", token, body }));
      form.reset();
      setDone(t("passwordChanged"));
      onChanged?.();
    } catch (err) {
      setError(toApiError(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} className="glass-panel grid items-end gap-4 p-6 sm:grid-cols-2 sm:p-8">
      <div className="sm:col-span-2">{heading ?? <h2>{t("changePassword")}</h2>}</div>
      <label className="field sm:col-span-2">
        {t("currentPassword")}
        <input name="current_password" type="password" required autoComplete="current-password" className="glass-input" />
      </label>
      <label className="field">
        {t("newPassword")}
        <input name="new_password" type="password" required minLength={8} autoComplete="new-password" className="glass-input" />
      </label>
      <label className="field">
        {t("confirmPassword")}
        <input name="confirm_password" type="password" required minLength={8} autoComplete="new-password" className="glass-input" />
      </label>
      <div className="grid gap-4 sm:col-span-2">
        <FormError error={error} />
        <Success>{done}</Success>
        <button className="btn justify-self-start" disabled={busy}>
          {t("changePassword")}
        </button>
      </div>
    </form>
  );
}
