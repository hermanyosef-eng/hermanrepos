"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api, toApiError, type ApiError } from "@/lib/api";
import type { Session } from "@/lib/types";
import { ChannelField, CodeField, type Challenge } from "./CodeFields";
import { FormError } from "./FormError";
import { RememberMe } from "./RememberMe";

/** Masuk dengan kode sekali pakai. Tanpa challenge, user memintanya dulu; dengan challenge (browser baru) langsung mengisi kode. */
interface Props {
  initial?: Challenge;
  remember: boolean;
  onRemember: (remember: boolean) => void;
  onSession: (s: Session) => void;
  onBack: () => void;
}

export function CodeLogin({ initial, remember, onRemember, onSession, onBack }: Props) {
  const t = useTranslations();
  const [challenge, setChallenge] = useState(initial);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = Object.fromEntries(new FormData(e.currentTarget));
    setBusy(true);
    setError(null);
    try {
      if (challenge) onSession(await api<Session>("/auth/code/verify", { method: "POST", body: { challenge_id: challenge.challenge_id, code: form.code, remember } }));
      else setChallenge(await api<Challenge>("/auth/code/request", { method: "POST", body: { ...form, purpose: "login" } }));
    } catch (err) {
      setError(toApiError(err));
    }
    setBusy(false);
  }

  return (
    <form onSubmit={submit} className="glass-panel grid gap-4 p-5 sm:p-8">
      <div>
        <h1>{t(initial ? "code.deviceTitle" : "code.title")}</h1>
        <p className="mt-2">{t(initial ? "code.deviceNote" : "code.note")}</p>
      </div>
      <FormError error={error} />
      {challenge ? (
        <CodeField />
      ) : (
        <>
          <label className="field">
            {t("common.identifier")}
            <input name="identifier" required autoCapitalize="none" autoComplete="username" className="glass-input" />
          </label>
          <ChannelField />
        </>
      )}
      {challenge && <RememberMe checked={remember} onChange={onRemember} />}
      <button className="btn" disabled={busy}>
        {t(challenge ? "code.verify" : "code.send")}
      </button>
      <button type="button" className="justify-self-start underline underline-offset-4" onClick={onBack}>
        {t("code.withPassword")}
      </button>
    </form>
  );
}
