"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import type { Profile, Session } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { FormError } from "./FormError";
import { Modal } from "./Modal";

interface Props {
  token: string;
  /** Pengganti membuka dashboard setelah mode space owner aktif. */
  onDone?: () => void;
}

/** Mengaktifkan mode space owner, lalu membuka dashboard-nya. Token baru membawa hak akses itu. */
export function BecomeOwnerModal({ token, onClose, onDone }: Props & { onClose: () => void }) {
  const t = useTranslations();
  const router = useRouter();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [loadError, setLoadError] = useState<ApiError | null>(null);
  const { error, busy, run } = useSubmit(() => {
    onClose();
    if (onDone) onDone();
    else router.push("/owner/dashboard");
  });

  // Lokasi dan telepon yang sudah ada di profil langsung terisi.
  useEffect(() => {
    api<Profile>("/users/me", { token })
      .then(setProfile)
      .catch((err: unknown) => {
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setLoadError(apiErr);
      });
  }, [token]);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      setSession(await api<Session>("/users/me/become-spaceowner", { method: "POST", token, body }));
      return "";
    });
  }

  return (
    <Modal title={t("nav.becomeOwner")} onClose={onClose}>
      <p>{t("profile.ownerForm")}</p>
      <FormError error={error ?? loadError} />
      {!profile && !loadError && <p role="status">{t("profile.loading")}</p>}
      {profile && (
        <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
          <label className="field sm:col-span-2">
            {t("profile.businessName")}
            <input
              name="business_name"
              defaultValue={profile.business_name ?? ""}
              required
              minLength={2}
              maxLength={120}
              autoFocus
              autoComplete="organization"
              className="glass-input"
            />
          </label>
          <label className="field">
            {t("common.location")}
            <input
              name="location"
              defaultValue={profile.location ?? ""}
              required
              maxLength={120}
              placeholder="Jakarta Selatan"
              autoComplete="address-level2"
              className="glass-input"
            />
          </label>
          <label className="field">
            {t("common.phone")}
            <input
              name="phone"
              type="tel"
              defaultValue={profile.phone ?? ""}
              required
              minLength={7}
              maxLength={20}
              placeholder="0812 3456 7890"
              autoComplete="tel"
              className="glass-input"
            />
          </label>
          <div className="flex flex-wrap gap-3 sm:col-span-2">
            <button className="btn" disabled={busy}>
              {t("profile.ownerActivate")}
            </button>
            <button type="button" className="btn-quiet px-6" onClick={onClose}>
              {t("common.cancel")}
            </button>
          </div>
        </form>
      )}
    </Modal>
  );
}

export function BecomeOwnerButton({ token, onDone, className = "" }: Props & { className?: string }) {
  const t = useTranslations("nav");
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" className={`btn ${className}`} onClick={() => setOpen(true)}>
        {t("becomeOwner")}
      </button>
      {open && <BecomeOwnerModal token={token} onDone={onDone} onClose={() => setOpen(false)} />}
    </>
  );
}
