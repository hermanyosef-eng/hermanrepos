"use client";

import { Lock } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { IdentityForm } from "@/components/IdentityForm";
import { PasswordForm } from "@/components/PasswordForm";
import { PhoneInput } from "@/components/PhoneInput";
import { useCountry } from "@/components/RegionConfig";
import { Success } from "@/components/Success";
import { api, getSession, patchSessionUser, setSession, toApiError, type ApiError } from "@/lib/api";
import { isAdmin, OFFICIAL_HOST, isPartner } from "@/lib/roles";
import type { Kyc, Profile } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useSubmit } from "@/lib/useSubmit";
import { AvatarEditor } from "./AvatarEditor";
import { DeleteAccount } from "./DeleteAccount";
import { ModeSummary, type ProfileMode } from "./ModeSummary";

/**
 * /profile mengatur nama asli dan alias, sama untuk customer dan admin. /owner/profile mengatur nama toko dan kontak brandnya.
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
  const account = mode !== "owner";
  const brand = profile?.owner_display_name ?? null;
  const badge = { customer: "nav.groupCustomer", owner: "nav.groupOwner", admin: "nav.groupAdmin" } as const;
  return (
    <div className={`grid max-w-3xl grid-cols-1 gap-5 ${account ? "mx-auto w-full" : ""}`}>
      {/* Di area space owner judulnya sudah ada di top bar. */}
      {account && <h1>{t("profile.title")}</h1>}
      <FormError error={error} />
      {session === null && account && (
        <Link href="/auth?next=/profile" className="btn justify-self-start">
          {t("profile.signIn")}
        </Link>
      )}
      {session && !profile && !error && <p role="status">{t("profile.loading")}</p>}
      {session && profile && (
        <>
          <AvatarEditor
            profile={profile}
            {...(account
              ? { title: profile.display_name ?? profile.name, subtitle: profile.display_name ? profile.name : undefined, initialsFrom: profile.name }
              : { title: brand ?? (isAdmin(profile.role) ? OFFICIAL_HOST : t("profile.brandMissing")), initialsFrom: brand ?? profile.name })}
            badge={t(badge[mode])}
            onChanged={(avatar_url) => setProfile((p) => p && { ...p, avatar_url })}
            onBusy={setUploading}
          >
            <ModeSummary mode={mode} profile={profile} />
          </AvatarEditor>
          {mode === "customer" && !isAdmin(profile.role) && profile.kyc_status !== "VERIFIED" && <CustomerIdentity profile={profile} onChanged={load} />}
          {mode === "customer" && !isPartner(profile) && <OwnerInvite />}
          {mode === "owner" ? (
            <BrandForm profile={profile} uploading={uploading} onSaved={setProfile} />
          ) : (
            <>
              <ProfileForm profile={profile} uploading={uploading} onSaved={setProfile} />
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

/** Verifikasi identitas customer. Hilang begitu terverifikasi; statusnya lalu tampil sebagai centang hijau di ringkasan. */
function CustomerIdentity({ profile, onChanged }: { profile: Profile; onChanged: () => Promise<void> }) {
  const t = useTranslations("profile");
  const [kyc, setKyc] = useState<Kyc | null | undefined>(undefined);
  useEffect(() => {
    api<Kyc | null>("/kyc/me")
      .then(setKyc)
      .catch(() => setKyc(null));
  }, []);
  if (kyc === undefined) return null;
  return (
    <section id="identity" className="glass-panel grid scroll-mt-24 gap-4 p-6 sm:p-8" aria-labelledby="identity-title">
      <h2 id="identity-title">{t("identity")}</h2>
      <IdentityForm
        kyc={kyc}
        account={profile}
        onSubmitted={(k) => {
          setKyc(k);
          void onChanged();
        }}
      />
    </section>
  );
}

/** Ajakan menyewakan space untuk customer biasa. */
function OwnerInvite() {
  const t = useTranslations("profile");
  return (
    <section className="glass-panel flex flex-wrap items-center justify-between gap-4 p-6">
      <div className="min-w-0 flex-1 basis-64">
        <h2 className="text-lg">{t("ownerInvite")}</h2>
        <p className="mt-1">{t("ownerInviteText")}</p>
      </div>
      <Link href="/become-spaceowner" className="btn">
        {t("ownerUpgrade")}
      </Link>
    </section>
  );
}

const ALIAS = {
  personal: { name: "display_name", label: "alias", hint: "aliasHint", max: 80, autoComplete: "nickname" },
  owner: { name: "owner_display_name", label: "ownerAlias", hint: "ownerAliasHint", max: 100, autoComplete: "organization" },
} as const;

interface FormProps {
  profile: Profile;
  uploading: boolean;
  onSaved: (p: Profile) => void;
}

async function saveProfile(body: object, path = "/users/me"): Promise<Profile> {
  const saved = await api<Profile>(path, { method: "PATCH", body });
  patchSessionUser({ full_name: saved.name, email: saved.email, is_verified: saved.is_verified, phone_verified: saved.phone_verified, display_name: saved.display_name, owner_display_name: saved.owner_display_name });
  return saved;
}

/** Nama publik: alias pribadi atau nama toko. Backend memeriksa isinya. */
function AliasField({ profile, kind }: { profile: Profile; kind: keyof typeof ALIAS }) {
  const t = useTranslations("profile");
  const alias = ALIAS[kind];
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
        {t(alias.hint)} {isAdmin(profile.role) && t("officialDefault", { name: OFFICIAL_HOST })}
      </p>
    </div>
  );
}

/** Nama toko dan kontak brand-nya. Nama asli hanya ditampilkan; nama asli, email, dan nomor pribadi diubah di /profile. */
function BrandForm({ profile, uploading, onSaved }: FormProps) {
  const t = useTranslations("profile");
  const [done, setDone] = useState<string | null>(null);
  const { error, busy, run } = useSubmit(setDone);
  const { phone } = useCountry(profile.registered_country);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    setDone(null);
    void run(async () => {
      onSaved(await saveProfile(body, "/owner/profile"));
      return t("brandSaved");
    });
  }

  return (
    <form onSubmit={submit} className="glass-panel grid gap-5 p-6 sm:p-8">
      <AliasField profile={profile} kind="owner" />
      <div className="grid gap-x-4 gap-y-1.5 sm:grid-cols-2">
        <label className="field">
          {t("brandPhone")}
          <input
            name="owner_contact_phone"
            // Backend menyimpannya dalam format internasional, jadi isiannya ikut diperbarui.
            key={profile.owner_contact_phone}
            type="tel"
            defaultValue={profile.owner_contact_phone ?? ""}
            maxLength={32}
            placeholder={phone.example}
            autoComplete="off"
            dir="ltr"
            aria-describedby="brand-contact-hint"
            className="glass-input rtl:text-end"
          />
        </label>
        <label className="field">
          {t("brandEmail")}
          <input
            name="owner_contact_email"
            type="email"
            defaultValue={profile.owner_contact_email ?? ""}
            maxLength={150}
            autoComplete="off"
            dir="ltr"
            aria-describedby="brand-contact-hint"
            className="glass-input rtl:text-end"
          />
        </label>
        <p id="brand-contact-hint" className="field-hint text-zinc-600 sm:col-span-2 dark:text-zinc-300">
          {t("brandContactHint")}
        </p>
      </div>
      <FormError error={error} />
      <Success>{done}</Success>
      <button className="btn justify-self-start" disabled={busy || uploading}>
        {t("brandSave")}
      </button>
      <div className="flex flex-wrap items-center gap-x-4 border-t border-zinc-900/10 pt-4 text-sm dark:border-white/10">
        <p className="wrap-anywhere text-zinc-600 dark:text-zinc-300">{t("legalShort", { name: profile.name })}</p>
        <Link href="/profile" className="inline-flex min-h-11 items-center underline underline-offset-4">
          {t("legalManage")}
        </Link>
      </div>
    </form>
  );
}

function ProfileForm({ profile, uploading, onSaved }: FormProps) {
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
      <div className="sm:col-span-2">
        <AliasField profile={profile} kind="personal" />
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
      <Addresses residential={profile.residential_address ?? ""} />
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

/** Alamat tinggal diisi di sini; alamat KTP berasal dari verifikasi identitas dan hanya ditampilkan. */
function Addresses({ residential }: { residential: string }) {
  const t = useTranslations();
  const [value, setValue] = useState(residential);
  const [ktp, setKtp] = useState("");
  useEffect(() => {
    api<Kyc | null>("/kyc/me")
      .then((k) => setKtp(k?.address ?? ""))
      .catch(() => undefined); // Tanpa alamat KTP, form tetap bisa dipakai.
  }, []);
  return (
    <div className="grid gap-2 sm:col-span-2">
      <label className="field">
        {t("profile.residentialAddress")}
        <textarea name="residential_address" value={value} onChange={(e) => setValue(e.target.value)} maxLength={500} rows={3} autoComplete="street-address" dir="auto" className="glass-input" />
      </label>
      {ktp && (
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <p className="min-w-0 wrap-anywhere text-zinc-600 dark:text-zinc-300">
            {t("profile.ktpAddress")}: <span dir="auto">{ktp}</span>
          </p>
          <button type="button" className="btn-quiet" onClick={() => setValue(ktp)}>
            {t("profile.sameAsKtp")}
          </button>
        </div>
      )}
    </div>
  );
}
