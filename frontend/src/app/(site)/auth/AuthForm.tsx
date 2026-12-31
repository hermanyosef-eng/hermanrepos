"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import type { Challenge } from "@/components/CodeFields";
import { CodeLogin } from "@/components/CodeLogin";
import { CountrySelect } from "@/components/CountrySelect";
import { FormError } from "@/components/FormError";
import { RememberMe } from "@/components/RememberMe";
import { OAuthButtons } from "@/components/OAuthButtons";
import { useRegionConfig } from "@/components/RegionConfig";
import { api, EXPIRED_KEY, getSession, setSession, toApiError, type ApiError } from "@/lib/api";
import type { Country } from "@/lib/address";
import type { Session } from "@/lib/types";

type Mode = "login" | "register";
type PublicRole = "RENTER" | "PROVIDER";

const ROLES = [
  { value: "RENTER", title: "auth.renter", desc: "auth.renterHint" },
  { value: "PROVIDER", title: "auth.host", desc: "auth.hostHint" },
] as const satisfies { value: PublicRole; title: string; desc: string }[];

export function AuthForm({ initialMode, initialRole, next }: { initialMode: Mode; initialRole: PublicRole; next?: string }) {
  const t = useTranslations();
  const router = useRouter();
  const [mode, setMode] = useState(initialMode);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const [role, setRole] = useState(initialRole);
  const [country, setCountry] = useState<Country>(useRegionConfig().country);
  const register = mode === "register";
  // undefined: form password; {}: masuk dengan kode; berisi challenge: browser baru menunggu kodenya.
  const [code, setCode] = useState<{ challenge?: Challenge }>();

  const [expired, setExpired] = useState(false);
  const [remember, setRemember] = useState(false);
  useEffect(() => {
    getSession(); // membuang sesi yang sudah habis dan menandainya
    setExpired(localStorage.getItem(EXPIRED_KEY) === "1");
  }, []);

  function signedIn(session: Session) {
    setSession(session);
    router.push(next ?? (session.user.is_spaceowner ? (register ? "/owner/onboarding" : "/owner/dashboard") : "/explore"));
  }

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = {
      ...Object.fromEntries(new FormData(e.currentTarget)),
      ...(register && role === "PROVIDER" ? { registered_country: country } : {}),
      ...(register ? {} : { remember }),
    };
    setBusy(true);
    setError(null);
    try {
      const result = await api<Session | (Challenge & { otp_required: true })>(register ? "/auth/register" : "/auth/login", { method: "POST", body });
      if ("otp_required" in result) {
        setCode({ challenge: result });
        setBusy(false);
      } else signedIn(result);
    } catch (err) {
      setError(toApiError(err));
      setBusy(false);
    }
  }

  if (code) return <CodeLogin initial={code.challenge} remember={remember} onRemember={setRemember} onSession={signedIn} onBack={() => setCode(undefined)} />;
  return (
    <form onSubmit={submit} className="glass-panel grid gap-4 p-5 sm:p-8">
      <h1>{register ? t("auth.signUp") : t("auth.signIn")}</h1>
      {expired && !register && (
        <p role="alert" className="rounded-2xl bg-danger/10 p-4 font-semibold text-rose-800 dark:bg-danger-soft/15 dark:text-rose-200">
          {t("errors.SESSION_EXPIRED")}
        </p>
      )}
      <FormError error={error} />
      {register && (
        <>
          <fieldset className="grid gap-2 sm:grid-cols-2">
            <legend className="field-label mb-2">{t("auth.registerAs")}</legend>
            {ROLES.map((r) => (
              <label
                key={r.value}
                className="cursor-pointer rounded-2xl border border-white/60 bg-white/50 p-4 transition-all duration-300 active:scale-[0.98] has-checked:bg-brand has-checked:text-on-brand has-focus-visible:outline-3 dark:border-white/10 dark:not-has-checked:bg-white/10"
              >
                <input type="radio" name="role" value={r.value} checked={r.value === role} onChange={() => setRole(r.value)} className="sr-only" />
                <span className="block font-semibold">{t(r.title)}</span>
                <span className="block text-sm">{t(r.desc)}</span>
              </label>
            ))}
          </fieldset>
          {role === "PROVIDER" && (
            <CountrySelect label={t("auth.country")} value={country} onChange={setCountry}>
              <span className="field-hint">{t("auth.countryHint")}</span>
            </CountrySelect>
          )}
          <label className="field">
            {t("profile.legalName")}
            <input name="full_name" required minLength={2} maxLength={100} autoComplete="name" className="glass-input" />
            <span className="field-hint">{t("profile.legalHint")}</span>
          </label>
          {role === "PROVIDER" && (
            <label className="field">
              {t("profile.ownerAlias")}
              <input name="owner_display_name" required minLength={2} maxLength={100} autoComplete="organization" className="glass-input" />
              <span className="field-hint">{t("profile.ownerAliasHint")}</span>
            </label>
          )}
        </>
      )}
      {register ? (
        <>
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
            {t("common.email")}
            <input name="email" type="email" required autoComplete="email" className="glass-input" />
          </label>
        </>
      ) : (
        <label className="field">
          {t("common.identifier")}
          <input name="identifier" required autoCapitalize="none" autoComplete="username" className="glass-input" />
        </label>
      )}
      <label className="field">
        {register ? t("common.passwordNew") : t("common.password")}
        <input
          name="password"
          type="password"
          required
          minLength={register ? 8 : undefined}
          autoComplete={register ? "new-password" : "current-password"}
          className="glass-input"
        />
      </label>
      {!register && <RememberMe checked={remember} onChange={setRemember} />}
      {!register && (
        <Link href="/forgot-password" className="justify-self-start underline underline-offset-4">
          {t("reset.forgot")}
        </Link>
      )}
      <button className="btn" disabled={busy}>
        {register ? t("auth.signUp") : t("auth.signIn")}
      </button>
      {!register && (
        <button type="button" className="btn-quiet justify-center py-3 font-semibold" onClick={() => setCode({})}>
          {t("code.title")}
        </button>
      )}
      <OAuthButtons next={next} />
      <button
        type="button"
        className="justify-self-start text-start underline underline-offset-4"
        onClick={() => {
          setMode(register ? "login" : "register");
          setError(null);
        }}
      >
        {register ? t("auth.toSignIn") : t("auth.toSignUp")}
      </button>
    </form>
  );
}
