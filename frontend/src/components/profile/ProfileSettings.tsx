"use client";

import { Lock } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { PasswordForm } from "@/components/PasswordForm";
import { PhoneInput } from "@/components/PhoneInput";
import { Success } from "@/components/Success";
import { api, getSession, patchSessionUser, setSession, toApiError, type ApiError } from "@/lib/api";
import { canOwnSpaces, isAdmin, OFFICIAL_HOST } from "@/lib/roles";
import type { Profile, Session } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";
import { AvatarEditor } from "./AvatarEditor";
import { DeleteAccount } from "./DeleteAccount";
import { ModeSummary, type ProfileMode } from "./ModeSummary";

/**
 * Satu akun, satu nama asli. Customer dan admin mengelola identitas akunnya di profil masing-masing;
 * profil space owner hanya berisi nama toko.
 */
export function ProfileSettings({ mode }: { mode: ProfileMode }) {
  const t = useTranslations();
  const session = useSession();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [uploading, setUploading] = useState(false);
  const userId = session?.user.id;

  const load = useCallback(async () => {
    if (!userId) return;
    try {
      const p = await api<Profile>("/users/me");
      setProfile(p);
      setError(null);
      // Foto bisa saja diganti dari perangkat lain.
      if (getSession()?.user.avatar_url !== p.avatar_url) patchSessionUser({ avatar_url: p.avatar_url });
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [userId]);
  useEffect(() => void load(), [load]);

  if (session === undefined) return null;
  const customer = mode === "customer";
  const brand = profile?.owner_display_name ?? null;
  const badge = { customer: "nav.groupCustomer", owner: "nav.groupOwner", admin: "nav.groupAdmin" } as const;
  return (
    <div className={`grid max-w-3xl grid-cols-1 gap-5 ${customer ? "mx-auto" : ""}`}>
      {/* Di area admin dan space owner judulnya sudah ada di top bar. */}
      {customer && <h1>{t("profile.title")}</h1>}
      <FormError error={error} />
      {session === null && customer && (
        <Link href="/auth?next=/profile" className="btn justify-self-start">
          {t("profile.signIn")}
        </Link>
      )}
      {session && !profile && !error && <p role="status">{t("profile.loading")}</p>}
      {session && profile && (
        <>
          <AvatarEditor
            profile={profile}
            {...{
              customer: { title: profile.customer_display_name ?? profile.name, subtitle: profile.customer_display_name ? profile.name : undefined, initialsFrom: profile.name },
              owner: { title: brand ?? (isAdmin(profile.role) ? OFFICIAL_HOST : t("profile.brandMissing")), initialsFrom: brand ?? profile.name },
              admin: { title: profile.name, initialsFrom: profile.name },
            }[mode]}
            badge={t(badge[mode])}
            onChanged={(avatar_url) => setProfile((p) => p && { ...p, avatar_url })}
            onBusy={setUploading}
          >
            <ModeSummary mode={mode} profile={profile} />
          </AvatarEditor>
          {customer && <OwnerMode session={session} brand={brand} />}
          {mode === "owner" ? (
            <BrandForm profile={profile} uploading={uploading} onSaved={setProfile} />
          ) : (
            <>
              <ProfileForm profile={profile} mode={mode} uploading={uploading} onSaved={setProfile} />
              {/* Password baru memperpanjang masa berlakunya untuk co_admin. */}
              {profile.has_password && <PasswordForm onChanged={() => void load()} />}
              {!isAdmin(session.user.role) && <DeleteAccount hasPassword={profile.has_password} />}
            </>
          )}
        </>
      )}
    </div>
  );
}

/** Ajakan menyewakan space, atau pintu ke dashboard kalau sudah aktif. */
function OwnerMode({ session, brand }: { session: Session; brand: string | null }) {
  const t = useTranslations();
  const active = canOwnSpaces(session.user);
  return (
    <section className="glass-panel flex flex-wrap items-center justify-between gap-4 p-6 sm:p-8">
      <div className="min-w-0 flex-1 basis-64">
        <h2 className="wrap-anywhere">{active ? (brand ?? t("roles.spaceowner")) : t("profile.ownerInvite")}</h2>
        <p className="mt-1">{active ? t("profile.ownerActive") : t("profile.ownerInviteText")}</p>
      </div>
      {active ? (
        <Link href="/owner/dashboard" className="btn">
          {t("nav.ownerDashboard")}
        </Link>
      ) : (
        <Link href="/owner/onboarding" className="btn">
          {t("nav.becomeOwner")}
        </Link>
      )}
    </section>
  );
}

const ALIAS = {
  customer: { name: "customer_display_name", label: "customerAlias", hint: "customerAliasHint", max: 80, autoComplete: "nickname" },
  owner: { name: "owner_display_name", label: "ownerAlias", hint: "ownerAliasHint", max: 100, autoComplete: "organization" },
} as const;

interface FormProps {
  profile: Profile;
  uploading: boolean;
  onSaved: (p: Profile) => void;
}

async function saveProfile(body: object): Promise<Profile> {
  const saved = await api<Profile>("/users/me", { method: "PATCH", body });
  patchSessionUser({ full_name: saved.name, email: saved.email, is_verified: saved.is_verified, phone_verified: saved.phone_verified, customer_display_name: saved.customer_display_name, owner_display_name: saved.owner_display_name });
  return saved;
}

/** Nama publik untuk mode ini. Backend memeriksa isinya. */
function AliasField({ profile, mode }: { profile: Profile; mode: "customer" | "owner" }) {
  const t = useTranslations("profile");
  const alias = ALIAS[mode];
  return (
    <div className="grid gap-1.5">
      <label className="field">
        {t(alias.label)}
        <input
          name={alias.name}
          defaultValue={profile[alias.name] ?? ""}
          minLength={2}
          maxLength={alias.max}
          autoComplete={alias.autoComplete}
          aria-describedby="alias-hint"
          className="glass-input"
        />
      </label>
      <p id="alias-hint" className="field-hint text-zinc-600 dark:text-zinc-300">
        {t(alias.hint)} {mode === "owner" && isAdmin(profile.role) && t("brandDefault", { name: OFFICIAL_HOST })}
      </p>
    </div>
  );
}

/** Nama toko saja. Nama asli hanya ditampilkan, dan diubah di profil customer atau admin. */
function BrandForm({ profile, uploading, onSaved }: FormProps) {
  const t = useTranslations("profile");
  const [done, setDone] = useState<string | null>(null);
  const { error, busy, run } = useSubmit(setDone);
  const admin = isAdmin(profile.role);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    setDone(null);
    void run(async () => {
      onSaved(await saveProfile(body));
      return t("brandSaved");
    });
  }

  return (
    <form onSubmit={submit} className="glass-panel grid gap-5 p-6 sm:p-8">
      <AliasField profile={profile} mode="owner" />
      <FormError error={error} />
      <Success>{done}</Success>
      <button className="btn justify-self-start" disabled={busy || uploading}>
        {t("brandSave")}
      </button>
      <div className="flex flex-wrap items-center gap-x-4 border-t border-zinc-900/10 pt-4 text-sm dark:border-white/10">
        <p className="wrap-anywhere text-zinc-600 dark:text-zinc-300">{t("legalShort", { name: profile.name })}</p>
        <Link href={admin ? "/admin/profile" : "/profile"} className="inline-flex min-h-11 items-center underline underline-offset-4">
          {t(admin ? "legalManageAdmin" : "legalManage")}
        </Link>
      </div>
    </form>
  );
}

function ProfileForm({ profile, mode, uploading, onSaved }: FormProps & { mode: "customer" | "admin" }) {
  const t = useTranslations();
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const locked = profile.kyc_status === "VERIFIED";

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    setBusy(true);
    setError(null);
    setDone(null);
    try {
      const saved = await saveProfile(body);
      setDone(saved.email === profile.email ? t("profile.saved") : t("profile.savedEmail"));
      onSaved(saved);
    } catch (err) {
      setError(toApiError(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} className="glass-panel grid gap-4 p-6 sm:grid-cols-2 sm:p-8">
      <div className="sm:col-span-2">
        <h2>{t("profile.edit")}</h2>
        {profile.username && <p className="mt-1">{t("profile.usernameIs", { username: profile.username })}</p>}
      </div>
      {/* Admin tidak punya alias customer; yang tampil hanya nama brand-nya sebagai host. */}
      <div className="sm:col-span-2">
        <AliasField profile={profile} mode={mode === "admin" ? "owner" : "customer"} />
      </div>
      <div className="grid content-start gap-1.5">
        <label className="field">
          {t("profile.legalName")}
          <span className="relative block">
            <input
              name="name"
              key={profile.name}
              defaultValue={profile.name}
              required
              readOnly={locked}
              minLength={2}
              maxLength={100}
              autoComplete="name"
              aria-describedby="name-hint"
              className="glass-input w-full read-only:pe-11 read-only:text-zinc-600 dark:read-only:text-zinc-300"
            />
            {locked && <Lock className="pointer-events-none absolute end-4 top-1/2 size-4 -translate-y-1/2" strokeWidth={1.75} aria-hidden />}
          </span>
        </label>
        <p id="name-hint" className="field-hint text-zinc-600 dark:text-zinc-300">
          {t(locked ? "profile.legalLocked" : "profile.legalHint")}
        </p>
      </div>
      <label className="field">
        {t("common.email")}
        <input name="email" type="email" defaultValue={profile.email} required autoComplete="email" className="glass-input" />
        {!profile.is_verified && <span className="field-hint">{t("profile.unverified")}</span>}
      </label>
      <PhoneInput label={t("common.phone")} country={profile.registered_country} defaultValue={profile.phone ?? ""} />
      <label className="field">
        {t("common.location")}
        <input
          name="location"
          defaultValue={profile.location ?? ""}
          maxLength={120}
          autoComplete="address-level2"
          className="glass-input"
        />
      </label>
      <div className="grid gap-4 sm:col-span-2">
        <FormError error={error} />
        <Success>{done}</Success>
        <button className="btn justify-self-start" disabled={busy || uploading}>
          {t("profile.save")}
        </button>
      </div>
    </form>
  );
}
