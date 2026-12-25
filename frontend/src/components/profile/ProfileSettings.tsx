"use client";

import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { PasswordForm } from "@/components/PasswordForm";
import { Success } from "@/components/Success";
import { api, getSession, patchSessionUser, setSession, toApiError, type ApiError } from "@/lib/api";
import { canOwnSpaces } from "@/lib/roles";
import type { Profile, Session } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { AvatarEditor } from "./AvatarEditor";
import { ModeSummary, type ProfileMode } from "./ModeSummary";

/** Satu akun, tiga tampilan: form-nya sama, kartu identitasnya mengikuti mode yang sedang dipakai. */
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
            brand={mode === "owner" ? profile.business_name : null}
            badge={t(badge[mode])}
            onChanged={(avatar_url) => setProfile((p) => p && { ...p, avatar_url })}
            onBusy={setUploading}
          >
            <ModeSummary mode={mode} profile={profile} />
          </AvatarEditor>
          {customer && <OwnerMode session={session} brand={profile.business_name} />}
          <ProfileForm profile={profile} owner={mode === "owner"} uploading={uploading} onSaved={setProfile} />
          {/* Password baru memperpanjang masa berlakunya untuk co_admin. */}
          {profile.has_password && <PasswordForm onChanged={() => void load()} />}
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

function ProfileForm({ profile, owner, uploading, onSaved }: { profile: Profile; owner: boolean; uploading: boolean; onSaved: (p: Profile) => void }) {
  const t = useTranslations();
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    setBusy(true);
    setError(null);
    setDone(null);
    try {
      const saved = await api<Profile>("/users/me", { method: "PATCH", body });
      setDone(saved.email === profile.email ? t("profile.saved") : t("profile.savedEmail"));
      onSaved(saved);
      patchSessionUser({ full_name: saved.name, email: saved.email, is_verified: saved.is_verified, phone_verified: saved.phone_verified, business_name: saved.business_name });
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
      <label className="field">
        {t("common.fullName")}
        <input name="name" defaultValue={profile.name} required minLength={2} maxLength={100} autoComplete="name" className="glass-input" />
      </label>
      <label className="field">
        {t("common.email")}
        <input name="email" type="email" defaultValue={profile.email} required autoComplete="email" className="glass-input" />
        {!profile.is_verified && <span className="field-hint">{t("profile.unverified")}</span>}
      </label>
      <label className="field">
        {t("common.phone")}
        <input
          name="phone"
          type="tel"
          defaultValue={profile.phone ?? ""}
          maxLength={20}
          placeholder="0812 3456 7890"
          autoComplete="tel"
          className="glass-input"
        />
      </label>
      <label className="field">
        {t("common.location")}
        <input
          name="location"
          defaultValue={profile.location ?? ""}
          maxLength={120}
          placeholder="Jakarta Selatan"
          autoComplete="address-level2"
          className="glass-input"
        />
      </label>
      {owner && (
        <label className="field sm:col-span-2">
          {t("profile.businessName")}
          <input
            name="business_name"
            defaultValue={profile.business_name ?? ""}
            minLength={2}
            maxLength={120}
            autoComplete="organization"
            className="glass-input"
          />
          <span className="field-hint">{t("profile.businessHint")}</span>
        </label>
      )}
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
