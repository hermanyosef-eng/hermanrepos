"use client";

import { useRouter } from "next/navigation";
import type { FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, setSession } from "@/lib/api";
import type { Session } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

export function InviteForm() {
  const t = useTranslations();
  const router = useRouter();
  const { error, busy, run } = useSubmit(() => router.replace("/admin"));

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = { ...Object.fromEntries(new FormData(e.currentTarget)), token: window.location.hash.slice(1) };
    void run(async () => {
      setSession(await api<Session>("/auth/admin/invitations/accept", { method: "POST", body }));
      return "";
    });
  }

  return (
    <form onSubmit={submit} className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
      <div>
        <h1>{t("admin.inviteTitle")}</h1>
        <p className="mt-2">{t("admin.inviteNote")}</p>
      </div>
      <FormError error={error} />
      <label className="field">
        {t("profile.legalName")}
        <input name="full_name" required minLength={2} maxLength={100} autoComplete="name" className="glass-input" />
      </label>
      <label className="field">
        {t("common.usernameOptional")}
        <input
          name="username"
          minLength={3}
          maxLength={30}
          pattern="[A-Za-z0-9][A-Za-z0-9_.]*"
          title={t("common.usernameHint")}
          autoCapitalize="none"
          autoComplete="username"
          className="glass-input"
        />
      </label>
      <label className="field">
        {t("common.passwordNew")}
        <input name="password" type="password" required minLength={8} autoComplete="new-password" className="glass-input" />
      </label>
      <button className="btn" disabled={busy}>
        {t("auth.signUp")}
      </button>
    </form>
  );
}
