"use client";

import { useRouter } from "next/navigation";
import { useEffect, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { useCountry, usePhoneLabel } from "@/components/RegionConfig";
import { api, setSession } from "@/lib/api";
import type { Session } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";

export function CompleteProfileForm({ next }: { next: string }) {
  const t = useTranslations();
  const router = useRouter();
  const session = useSession();
  const phoneLabel = usePhoneLabel();
  const { phone } = useCountry();
  // Juga berlaku setelah formulirnya tersimpan.
  const complete = !!session && session.user.profile_completed !== false;
  const { error, busy, run } = useSubmit(() => undefined);
  useEffect(() => {
    if (complete) router.replace(next);
  }, [complete, next, router]);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      setSession(await api<Session>("/users/me/complete-profile", { method: "POST", body }));
      return "";
    });
  }

  if (!session || complete) return null;
  return (
    <form onSubmit={submit} className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
      <div>
        <h1>{t("meta.completeProfile")}</h1>
        <p className="mt-2">{t("auth.completeNote")}</p>
      </div>
      <FormError error={error} />
      <label className="field">
        {t("common.username")}
        <input
          name="username"
          required
          minLength={3}
          maxLength={30}
          pattern="[A-Za-z0-9][A-Za-z0-9_.]*"
          title={t("common.usernameHint")}
          autoCapitalize="none"
          autoComplete="username"
          className="glass-input"
        />
        <span className="field-hint">{t("common.usernameHint")}</span>
      </label>
      <label className="field">
        {phoneLabel}
        <input name="phone" type="tel" required minLength={7} maxLength={20} placeholder={phone.example} autoComplete="tel" className="glass-input" />
      </label>
      <label className="field">
        {t("common.location")}
        <input name="location" required maxLength={120} autoComplete="address-level2" className="glass-input" />
      </label>
      <button className="btn" disabled={busy}>
        {t("auth.completeSave")}
      </button>
    </form>
  );
}
