"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { useSubmit } from "@/lib/useSubmit";
import { FormError } from "./FormError";

/** Jawabannya selalu sama, supaya halaman ini tidak bisa dipakai mencari tahu siapa yang punya akun. */
export function ForgotPasswordForm({ admin }: { admin?: boolean }) {
  const t = useTranslations();
  const [sentTo, setSentTo] = useState("");
  const { error, busy, run } = useSubmit(setSentTo);
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const email = String(new FormData(e.currentTarget).get("email"));
    void run(async () => {
      await api(admin ? "/auth/admin/password/forgot" : "/auth/password/forgot", { method: "POST", body: { email } });
      return email;
    });
  }
  const back = (
    <Link href={admin ? "/admin/login" : "/auth"} className="justify-self-start underline underline-offset-4">
      {t("reset.back")}
    </Link>
  );
  if (sentTo)
    return (
      <section className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
        <h1>{t("reset.sentTitle")}</h1>
        <p role="status" className="wrap-anywhere">
          {t("reset.sent", { email: sentTo })}
        </p>
        {back}
      </section>
    );
  return (
    <form onSubmit={submit} className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
      <div>
        <h1>{t("reset.forgot")}</h1>
        <p className="mt-2">{t("reset.forgotNote")}</p>
      </div>
      <FormError error={error} />
      <label className="field">
        {t("common.email")}
        <input name="email" type="email" required maxLength={254} autoComplete="email" className="glass-input" />
      </label>
      <button className="btn" disabled={busy}>
        {t("reset.send")}
      </button>
      {back}
    </form>
  );
}
