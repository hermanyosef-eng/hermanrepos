"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, setSession } from "@/lib/api";
import { useSubmit } from "@/lib/useSubmit";

/** Dibuka dari link di email. Token-nya ada setelah "#", jadi tidak pernah sampai ke log server. */
export function ResetPasswordForm() {
  const t = useTranslations();
  const [login, setLogin] = useState("");
  const { error, busy, run } = useSubmit(setLogin);
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const password = String(new FormData(e.currentTarget).get("password"));
    void run(async () => {
      const { is_admin } = await api<{ is_admin: boolean }>("/auth/password/reset", { method: "POST", body: { password, token: window.location.hash.slice(1) } });
      setSession(null); // Sesi lama di browser ini juga sudah tidak berlaku.
      window.history.replaceState(null, "", window.location.pathname);
      return is_admin ? "/admin/login" : "/auth";
    });
  }
  if (login)
    return (
      <section className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
        <h1>{t("reset.doneTitle")}</h1>
        <p role="status">{t("reset.done")}</p>
        <Link href={login} className="btn justify-self-start">
          {t("auth.signIn")}
        </Link>
      </section>
    );
  return (
    <form onSubmit={submit} className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
      <h1>{t("reset.newTitle")}</h1>
      <FormError error={error} />
      {error?.code === "RESET_EXPIRED" && (
        <Link href="/forgot-password" className="justify-self-start underline underline-offset-4">
          {t("reset.again")}
        </Link>
      )}
      <label className="field">
        {t("common.passwordNew")}
        <input name="password" type="password" required minLength={8} maxLength={72} autoComplete="new-password" className="glass-input" />
      </label>
      <button className="btn" disabled={busy}>
        {t("reset.save")}
      </button>
    </form>
  );
}
