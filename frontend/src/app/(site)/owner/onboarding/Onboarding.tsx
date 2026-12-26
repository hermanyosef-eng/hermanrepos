"use client";

import { Check } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState, type FormEvent, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { BankAccounts } from "@/components/BankAccounts";
import { ContactVerification } from "@/components/ContactVerification";
import { FormError } from "@/components/FormError";
import { IdentityForm } from "@/components/IdentityForm";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import type { BankAccount, Kyc, Profile, Session } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";

interface Progress {
  profile: Profile;
  kyc: Kyc | null;
  accounts: BankAccount[];
}

/** next = tujuan setelah upgrade selesai. Tanpa next, yang membukanya sudah menjadi space owner. */
export function Onboarding({ next }: { next?: string }) {
  const session = useSession();
  return session ? <Wizard next={next} /> : null;
}

/** Empat langkah menjadi space owner. Progresnya dibaca dari backend, jadi bisa dilanjutkan kapan saja. */
function Wizard({ next }: { next?: string }) {
  const t = useTranslations();
  const router = useRouter();
  const [data, setData] = useState<Progress | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  const load = useCallback(async () => {
    try {
      const [profile, kyc, accounts] = await Promise.all([
        api<Profile>("/users/me"),
        api<Kyc | null>("/kyc/me"),
        api<BankAccount[]>("/bank-accounts/me"),
      ]);
      setData({ profile, kyc, accounts });
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, []);
  useEffect(() => void load(), [load]);

  if (!data) {
    return (
      <div className="mx-auto grid max-w-3xl gap-5">
        <h1>{t(next ? "meta.ownerOnboarding" : "meta.ownerVerification")}</h1>
        {error ? <FormError error={error} /> : <p role="status">{t("onboarding.loading")}</p>}
      </div>
    );
  }
  const { profile, kyc, accounts } = data;
  const steps: { key: "contact" | "identity" | "bank" | "business"; done: boolean; body: ReactNode }[] = [
    {
      key: "contact",
      done: profile.is_verified && profile.phone_verified,
      body: <ContactVerification profile={profile} countryLocked={profile.is_spaceowner || !!kyc} onChanged={(p) => setData({ ...data, profile: p })} />,
    },
    {
      key: "identity",
      done: !!kyc && kyc.status !== "REJECTED",
      body: <IdentityForm key={profile.registered_country} kyc={kyc} account={profile} onSubmitted={(k) => setData({ ...data, kyc: k })} />,
    },
    { key: "bank", done: accounts.length > 0, body: <BankAccounts country={profile.registered_country} accounts={accounts} onChanged={load} /> },
    {
      key: "business",
      done: profile.is_spaceowner,
      body: profile.is_spaceowner ? (
        <div className="grid justify-items-start gap-4">
          <p>{t("onboarding.activated")}</p>
          <Link href="/owner/dashboard" className="btn">
            {t("nav.ownerDashboard")}
          </Link>
        </div>
      ) : (
        <BusinessForm profile={profile} onActivated={() => router.push(next ?? "/owner/spaces")} />
      ),
    },
  ];
  // Langkah pertama yang belum selesai. Setelahnya belum bisa dibuka.
  const current = steps.findIndex((s) => !s.done);
  return (
    <div className="mx-auto grid max-w-3xl gap-5">
      <div>
        <h1>{t(next ? "meta.ownerOnboarding" : "meta.ownerVerification")}</h1>
        <p className="mt-2 text-pretty">{t(profile.is_spaceowner ? "onboarding.introOwner" : "onboarding.intro")}</p>
      </div>
      <FormError error={error} />
      <ol aria-label={t("onboarding.steps")} className="glass-panel px-5 sm:px-8">
        {steps.map(({ key, done, body }, i) => {
          // Kontak masih bisa diganti sampai identitas dikirim, karena keduanya harus dari negara yang sama.
          const open = i === current || (done && (key !== "contact" || !kyc));
          return (
            <li key={key} aria-current={i === current ? "step" : undefined} className="border-zinc-900/10 py-6 not-first:border-t dark:border-white/10">
              <div className="flex items-center gap-3">
                <span
                  className={`grid size-9 shrink-0 place-items-center rounded-full font-semibold ${
                    done ? "bg-emerald-500/15 text-emerald-800 dark:text-emerald-300" : i === current ? "bg-brand text-on-brand" : "bg-zinc-900/[0.06] text-zinc-500 dark:bg-white/10 dark:text-zinc-400"
                  }`}
                >
                  {done ? <Check className="size-5" strokeWidth={1.75} aria-label={t("onboarding.stepDone")} /> : i + 1}
                </span>
                <h2 className={done || i === current ? "" : "text-zinc-500 dark:text-zinc-400"}>{t(`onboarding.${key}`)}</h2>
              </div>
              {open && <div className="mt-5 sm:ps-12">{body}</div>}
            </li>
          );
        })}
      </ol>
    </div>
  );
}

/** Mengaktifkan mode space owner. Token barunya membawa hak akses itu. */
function BusinessForm({ profile, onActivated }: { profile: Profile; onActivated: () => void }) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onActivated);
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      setSession(await api<Session>("/users/me/become-spaceowner", { method: "POST", body }));
      return "";
    });
  }
  return (
    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
      <label className="field">
        {t("profile.ownerAlias")}
        <input name="owner_display_name" defaultValue={profile.owner_display_name ?? ""} required minLength={2} maxLength={100} autoComplete="organization" className="glass-input" />
        <span className="field-hint">{t("profile.ownerAliasHint")}</span>
      </label>
      <label className="field">
        {t("common.location")}
        <input name="location" defaultValue={profile.location ?? ""} required maxLength={120} placeholder="Jakarta Selatan" autoComplete="address-level2" className="glass-input" />
      </label>
      <div className="grid gap-4 sm:col-span-2">
        <FormError error={error} />
        <button className="btn justify-self-start" disabled={busy}>
          {t("profile.ownerActivate")}
        </button>
      </div>
    </form>
  );
}
