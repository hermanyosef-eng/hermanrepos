"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { useSubmit } from "@/lib/useSubmit";
import { ChannelField, CodeField, type Challenge } from "./CodeFields";
import { FormError } from "./FormError";

/** Minta kode, lalu isi kode bersama password baru. Jawaban permintaan kode selalu sama, punya akun atau tidak. */
export function ForgotPasswordForm({ admin }: { admin?: boolean }) {
  const t = useTranslations();
  const [challenge, setChallenge] = useState<Challenge | null>(null);
  const [done, setDone] = useState("");
  const { error, busy, run } = useSubmit(setDone);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      if (!challenge) {
        setChallenge(await api<Challenge>("/auth/code/request", { method: "POST", body: { ...form, purpose: "reset", admin: !!admin } }));
        return "";
      }
      await api("/auth/code/reset", { method: "POST", body: { challenge_id: challenge.challenge_id, code: form.code, password: form.password } });
      return "ok";
    });
  }
  const back = (
    <Link href={admin ? "/admin/login" : "/auth"} className="justify-self-start underline underline-offset-4">
      {t("reset.back")}
    </Link>
  );
  if (done)
    return (
      <section className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
        <h1>{t("reset.doneTitle")}</h1>
        <p role="status">{t("reset.done")}</p>
        {back}
      </section>
    );
  return (
    <form onSubmit={submit} className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
      <div>
        <h1>{t(challenge ? "reset.newTitle" : "reset.forgot")}</h1>
        {!challenge && <p className="mt-2">{t("reset.forgotNote")}</p>}
      </div>
      <FormError error={error} />
      {challenge ? (
        <>
          <CodeField />
          <label className="field">
            {t("common.passwordNew")}
            <input name="password" type="password" required minLength={8} maxLength={72} autoComplete="new-password" className="glass-input" />
          </label>
        </>
      ) : (
        <>
          <label className="field">
            {t("common.identifier")}
            <input name="identifier" required maxLength={254} autoCapitalize="none" autoComplete="username" className="glass-input" />
          </label>
          <ChannelField />
        </>
      )}
      <button className="btn" disabled={busy}>
        {t(challenge ? "reset.save" : "reset.send")}
      </button>
      {back}
    </form>
  );
}
