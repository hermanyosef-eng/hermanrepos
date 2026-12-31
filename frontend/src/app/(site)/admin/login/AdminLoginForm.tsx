"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, REPLACED_KEY, setSession, toApiError, type ApiError } from "@/lib/api";
import { isAdmin } from "@/lib/roles";
import type { Session } from "@/lib/types";
import { useSession } from "@/lib/useSession";

export function AdminLoginForm() {
  const t = useTranslations();
  const session = useSession();
  const router = useRouter();
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const loggedIn = isAdmin(session?.user.role);
  const [ended, setEnded] = useState<string | null>(null);
  useEffect(() => setEnded(localStorage.getItem(REPLACED_KEY)), []);

  // Berlaku setelah login berhasil dan juga saat admin yang sudah login membuka halaman ini.
  useEffect(() => {
    if (loggedIn) router.replace("/admin");
  }, [loggedIn, router]);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    setBusy(true);
    setError(null);
    try {
      const next = await api<Session>("/auth/admin/login", { method: "POST", body });
      localStorage.removeItem(REPLACED_KEY);
      setSession(next);
    } catch (err) {
      setError(toApiError(err));
      setBusy(false);
    }
  }

  if (session === undefined || loggedIn) return null;
  return (
    <form onSubmit={submit} className="glass-panel mx-auto mt-6 grid max-w-md gap-4 p-5 sm:p-8">
      <h1>{t("admin.login")}</h1>
      {ended && (
        <p role="alert" className="rounded-2xl bg-danger/10 p-4 font-semibold text-rose-800 dark:bg-danger-soft/15 dark:text-rose-200">
          {t(ended === "SESSION_IDLE" ? "errors.SESSION_IDLE" : "errors.SESSION_REPLACED")}
        </p>
      )}
      <FormError error={error} />
      <label className="field">
        {t("common.identifier")}
        <input name="identifier" required autoCapitalize="none" autoComplete="username" className="glass-input" />
      </label>
      <label className="field">
        {t("common.password")}
        <input name="password" type="password" required autoComplete="current-password" className="glass-input" />
      </label>
      <Link href="/admin/forgot-password" className="justify-self-start underline underline-offset-4">
        {t("reset.forgot")}
      </Link>
      <button className="btn" disabled={busy}>
        {t("common.signIn")}
      </button>
    </form>
  );
}
