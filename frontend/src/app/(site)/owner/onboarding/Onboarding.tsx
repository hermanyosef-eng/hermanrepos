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
import { capabilities, HOSTING_HOME } from "@/lib/roles";
import type { BankAccount, Capability, Kyc, Profile, Session } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";

interface Progress {
  profile: Profile;
  kyc: Kyc | null;
  accounts: BankAccount[];
}

/** goals = jenis hosting yang mau diaktifkan, next = tujuan setelahnya. Tanpa keduanya, yang membukanya sudah menjadi mitra. */
export function Onboarding({ next, goals = [] }: { next?: string; goals?: Capability[] }) {
  const session = useSession();
  return session ? <Wizard next={next} goals={goals} /> : null;
}

/** Empat langkah menjadi mitra. Progresnya dibaca dari backend, jadi bisa dilanjutkan kapan saja. */
function Wizard({ next, goals }: { next?: string; goals: Capability[] }) {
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
  const enabled = capabilities(profile);
  // Tanpa pilihan, yang belum menjadi mitra diaktifkan untuk menyewakan space.
  const wanted: Capability[] = goals.length > 0 || enabled.length > 0 ? goals : ["spaces"];
  const active = enabled.length > 0 && wanted.every((g) => enabled.includes(g));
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
      done: active,
      body: active ? (
        <div className="grid justify-items-start gap-4">
          <p>{t("onboarding.activated")}</p>
          <Link href={enabled.includes("spaces") ? "/owner/dashboard" : HOSTING_HOME[enabled[0]]} className="btn">
            {t("nav.ownerDashboard")}
          </Link>
        </div>
      ) : (
        <BusinessForm profile={profile} goals={wanted} onActivated={() => router.push(next ?? "/owner/spaces")} />
      ),
    },
  ];
  // Langkah pertama yang belum selesai. Setelahnya belum bisa dibuka.
  const current = steps.findIndex((s) => !s.done);
  return (
    <div className="mx-auto grid max-w-3xl gap-5">
      <div>
        <h1>{t(next ? "meta.ownerOnboarding" : "meta.ownerVerification")}</h1>
        <p className="mt-2 text-pretty">{t(active ? "onboarding.introOwner" : "onboarding.intro")}</p>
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

/** Mengaktifkan jenis hosting yang dipilih. Token barunya membawa hak akses itu. */
function BusinessForm({ profile, goals, onActivated }: { profile: Profile; goals: Capability[]; onActivated: () => void }) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onActivated);
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      setSession(await api<Session>("/users/me/partner-capabilities", { method: "POST", body: { ...body, capabilities: goals } }));
      return "";
    });
  }
  return (
    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
      <ul aria-label={t("onboarding.goals")} className="flex flex-wrap gap-2 sm:col-span-2">
        {goals.map((g) => (
          <li key={g} className="badge-info">
            {t(`onboarding.goal-${g}`)}
          </li>
        ))}
      </ul>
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
