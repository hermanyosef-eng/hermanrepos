"use client";

import { useEffect, useRef, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { Avatar } from "@/components/Avatar";
import { FormError } from "@/components/FormError";
import { useObjectURL } from "@/components/MediaPicker";
import { Success } from "@/components/Success";
import { UploadRow } from "@/components/UploadProgressBar";
import { api, ApiError, patchSessionUser, setSession, toApiError } from "@/lib/api";
import type { Profile } from "@/lib/types";
import { MB } from "@/lib/upload";
import { useUploads } from "@/lib/useUploads";

const TYPES = ["image/jpeg", "image/png", "image/webp"];
const MAX_BYTES = 5 * MB; // Sama dengan MaxAvatarBytes di auth-service.

interface Props {
  profile: Profile;
  /** Nama utama di mode ini. */
  title: string;
  /** Nama asli, kalau judulnya alias. */
  subtitle?: string;
  /** Sumber inisial selama belum ada foto. */
  initialsFrom: string;
  badge: string;
  /** Keterangan akun sesuai mode. */
  children: ReactNode;
  onChanged: (url: string | null) => void;
  /** Harus stabil. Dipakai untuk menahan tombol Simpan profil selama foto diupload. */
  onBusy: (busy: boolean) => void;
}

/** Foto profil langsung diupload begitu dipilih; preview-nya tampil selama menunggu. */
export function AvatarEditor({ profile, title, subtitle, initialsFrom, badge, children, onChanged, onBusy }: Props) {
  const t = useTranslations("profile");
  const input = useRef<HTMLInputElement>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const [removing, setRemoving] = useState(false);
  const uploads = useUploads<{ avatar_url: string }>("/users/me/avatar", {
    onDone: ({ avatar_url }) => {
      saved(avatar_url, t("photoSaved"));
      uploads.clear();
    },
  });
  const item = uploads.items[0];
  const preview = useObjectURL(item?.file);
  const busy = removing || uploads.busy;

  useEffect(() => {
    onBusy(uploads.busy);
    return () => onBusy(false);
  }, [onBusy, uploads.busy]);

  function saved(avatar_url: string | null, message: string) {
    onChanged(avatar_url);
    patchSessionUser({ avatar_url });
    setDone(message);
  }

  async function remove() {
    setRemoving(true);
    setError(null);
    setDone(null);
    try {
      await api("/users/me/avatar", { method: "DELETE" });
      saved(null, t("photoRemoved"));
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    } finally {
      setRemoving(false);
    }
  }

  function pick(file?: File) {
    if (!file) return;
    setDone(null);
    setError(null);
    if (!TYPES.includes(file.type)) return setError(new ApiError("", 415, [], "AVATAR_TYPE"));
    if (file.size > MAX_BYTES) return setError(new ApiError("", 413, [], "AVATAR_TOO_LARGE"));
    uploads.clear();
    uploads.add([file]);
  }

  return (
    <section className="glass-panel grid gap-4 p-6 sm:p-8 [&>[role=status]:empty]:-mt-4">
      <div className="flex flex-wrap items-center gap-5">
        <span className={`transition-opacity duration-300 ${busy ? "opacity-60" : ""}`}>
          <Avatar name={initialsFrom} url={preview ?? profile.avatar_url} size="lg" />
        </span>
        <div className="grid min-w-0 flex-1 basis-56 gap-1">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <h2 className="wrap-anywhere">{title}</h2>
            <span className="badge-brand">{badge}</span>
          </div>
          {subtitle && <p>{subtitle}</p>}
          <p className="text-sm text-zinc-500 dark:text-zinc-400">{t("photoHint")}</p>
          <div className="mt-2 flex flex-wrap gap-2">
            <button type="button" className="btn-quiet" disabled={busy} onClick={() => input.current?.click()}>
              {profile.avatar_url ? t("photoChange") : t("photoAdd")}
            </button>
            {profile.avatar_url && (
              <button
                type="button"
                className="btn-quiet text-danger dark:text-danger-soft"
                disabled={busy}
                onClick={() => void remove()}
              >
                {t("photoRemove")}
              </button>
            )}
          </div>
        </div>
      </div>
      <input
        ref={input}
        type="file"
        accept={TYPES.join(",")}
        aria-label={t("photoChange")}
        hidden
        onChange={(e) => {
          pick(e.target.files?.[0]);
          e.target.value = ""; // Supaya file yang sama bisa dipilih lagi setelah gagal.
        }}
      />
      {item && <UploadRow item={item} uploads={uploads} />}
      <FormError error={error} />
      <Success>{done}</Success>
      {children}
    </section>
  );
}
