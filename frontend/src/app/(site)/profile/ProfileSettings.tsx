"use client";

import Link from "next/link";
import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { BecomeOwnerButton } from "@/components/BecomeOwner";
import { FormError } from "@/components/FormError";
import { Success } from "@/components/Success";
import { api, ApiError, getSession, patchSessionUser, setSession, toApiError } from "@/lib/api";
import { canOwnSpaces, isAdmin } from "@/lib/roles";
import type { Profile, Session } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { AvatarEditor } from "./AvatarEditor";

export function ProfileSettings() {
  const t = useTranslations("profile");
  const session = useSession();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [uploading, setUploading] = useState(false);
  const admin = isAdmin(session?.user.role);
  const userId = session?.user.id;

  useEffect(() => {
    const token = getSession()?.access_token;
    if (!userId || admin || !token) return;
    api<Profile>("/users/me", { token })
      .then((p) => {
        setProfile(p);
        // Foto bisa saja diganti dari perangkat lain.
        if (getSession()?.user.avatar_url !== p.avatar_url) patchSessionUser({ avatar_url: p.avatar_url });
      })
      .catch((err: unknown) => {
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setError(apiErr);
      });
  }, [userId, admin]);

  if (session === undefined) return null;
  return (
    <div className="mx-auto grid max-w-3xl gap-5">
      <h1>{t("title")}</h1>
      <FormError error={error} />
      {session === null && (
        <Link href="/auth?next=/profile" className="btn justify-self-start">
          {t("signIn")}
        </Link>
      )}
      {admin && <p className="glass-panel p-6">{t("notForAdmin")}</p>}
      {session && !admin && !profile && !error && <p role="status">{t("loading")}</p>}
      {session && !admin && profile && (
        <>
          <AvatarEditor profile={profile} token={session.access_token} onChanged={(avatar_url) => setProfile((p) => p && { ...p, avatar_url })} onBusy={setUploading} />
          <OwnerMode session={session} brand={profile.business_name} />
          <ProfileForm profile={profile} owner={canOwnSpaces(session.user)} token={session.access_token} uploading={uploading} onSaved={setProfile} />
          <PasswordForm token={session.access_token} />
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
        <BecomeOwnerButton token={session.access_token} />
      )}
    </section>
  );
}

function ProfileForm({ profile, owner, token, uploading, onSaved }: { profile: Profile; owner: boolean; token: string; uploading: boolean; onSaved: (p: Profile) => void }) {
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
      const saved = await api<Profile>("/users/me", { method: "PATCH", token, body });
      setDone(saved.email === profile.email ? t("profile.saved") : t("profile.savedEmail"));
      onSaved(saved);
      patchSessionUser({ full_name: saved.name, email: saved.email, is_verified: saved.is_verified, business_name: saved.business_name });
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

function PasswordForm({ token }: { token: string }) {
  const t = useTranslations("profile");
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const { confirm_password, ...body } = Object.fromEntries(new FormData(form));
    setError(null);
    setDone(null);
    if (confirm_password !== body.new_password) {
      setError(new ApiError(t("mismatch"), 422));
      return;
    }
    setBusy(true);
    try {
      // Sesi lama tidak bisa diperpanjang lagi, jadi browser ini langsung memakai sesi yang baru.
      setSession(await api<Session>("/users/me/password", { method: "PATCH", token, body }));
      form.reset();
      setDone(t("passwordChanged"));
    } catch (err) {
      setError(toApiError(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} className="glass-panel grid gap-4 p-6 sm:grid-cols-2 sm:p-8">
      <h2 className="sm:col-span-2">{t("changePassword")}</h2>
      <label className="field sm:col-span-2">
        {t("currentPassword")}
        <input name="current_password" type="password" required autoComplete="current-password" className="glass-input" />
      </label>
      <label className="field">
        {t("newPassword")}
        <input name="new_password" type="password" required minLength={8} autoComplete="new-password" className="glass-input" />
      </label>
      <label className="field">
        {t("confirmPassword")}
        <input name="confirm_password" type="password" required minLength={8} autoComplete="new-password" className="glass-input" />
      </label>
      <div className="grid gap-4 sm:col-span-2">
        <FormError error={error} />
        <Success>{done}</Success>
        <button className="btn justify-self-start" disabled={busy}>
          {t("changePassword")}
        </button>
      </div>
    </form>
  );
}
