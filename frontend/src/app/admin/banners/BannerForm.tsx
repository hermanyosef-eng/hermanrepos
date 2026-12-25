"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { MediaPicker } from "@/components/MediaPicker";
import { Modal } from "@/components/Modal";
import { api, ApiError } from "@/lib/api";
import { BANNER_CATEGORIES, type AdminBanner } from "@/lib/types";
import { checkBanner, checkBannerSize } from "@/lib/upload";
import { useSubmit } from "@/lib/useSubmit";
import { useUploads } from "@/lib/useUploads";

interface Props {
  /** Kosong berarti banner baru. */
  banner?: AdminBanner;
  /** Kuota banner aktif sudah habis. */
  full: boolean;
  onClose: () => void;
  onSaved: () => void;
}

export function BannerForm({ banner, full, onClose, onSaved }: Props) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onSaved);
  const uploads = useUploads<{ image_url: string }>("/admin/banners/image", { check: checkBanner, inspect: checkBannerSize });
  const [link, setLink] = useState(banner?.link_url ?? "");
  const image = uploads.results[0]?.image_url ?? banner?.image_url;

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const text = (name: string) => String(form.get(name) ?? "").trim();
    const time = (name: string) => (text(name) ? new Date(text(name)).toISOString() : null);
    void run(async () => {
      if (!image) throw new ApiError("", 422, [], "BANNER_IMAGE_REQUIRED");
      await api(banner ? `/admin/banners/${banner.id}` : "/admin/banners", {
        method: banner ? "PATCH" : "POST",
        body: {
          title: text("title"),
          category: text("category"),
          image_url: image,
          link_url: link.trim() || null,
          open_in_new_tab: link.trim() !== "" && form.has("open_in_new_tab"),
          is_active: form.has("is_active"),
          starts_at: time("starts_at"),
          ends_at: time("ends_at"),
        },
      });
      return "";
    });
  }

  return (
    <Modal title={t(banner ? "banners.editTitle" : "banners.add")} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
        <div className="grid gap-3 sm:col-span-2">
          {image && <img src={image} alt="" className="aspect-[3/1] w-full rounded-2xl object-cover" />}
          <MediaPicker label={t(image ? "banners.changeImage" : "banners.pickImage")} hint={t("banners.imageHint")} accept="image/jpeg,image/png,image/webp" uploads={uploads} />
        </div>
        <label className="field sm:col-span-2">
          {t("common.title")}
          <input name="title" defaultValue={banner?.title} required maxLength={160} dir="auto" className="glass-input" />
          <span className="field-hint">{t("banners.titleHint")}</span>
        </label>
        <label className="field sm:col-span-2">
          {t("common.category")}
          <select name="category" defaultValue={banner?.category ?? "promo"} className="glass-input">
            {BANNER_CATEGORIES.map((c) => (
              <option key={c} value={c}>
                {t(`banners.category-${c}`)}
              </option>
            ))}
          </select>
        </label>
        <label className="field sm:col-span-2">
          {t("banners.link")}
          <input value={link} onChange={(e) => setLink(e.target.value)} maxLength={2048} dir="ltr" inputMode="url" placeholder="/explore" className="glass-input" />
          <span className="field-hint">{t("banners.linkHint")}</span>
        </label>
        {link.trim() !== "" && <Check name="open_in_new_tab" label={t("banners.newTab")} on={banner?.open_in_new_tab ?? false} />}
        <label className="field sm:col-start-1">
          {t("banners.startsAt")}
          <input name="starts_at" type="datetime-local" defaultValue={toInput(banner?.starts_at)} className="glass-input" />
          <span className="field-hint">{t("banners.startsHint")}</span>
        </label>
        <label className="field">
          {t("banners.endsAt")}
          <input name="ends_at" type="datetime-local" defaultValue={toInput(banner?.ends_at)} className="glass-input" />
          <span className="field-hint">{t("banners.endsHint")}</span>
        </label>
        <p className="text-sm text-zinc-600 sm:col-span-2 dark:text-zinc-300">{t("banners.scheduleHint")}</p>
        <Check name="is_active" label={t("banners.activate")} on={banner?.is_active ?? !full} />
        <div className="grid gap-4 sm:col-span-2">
          <FormError error={error} />
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" className="btn-quiet px-6 py-3" onClick={onClose}>
              {t("common.cancel")}
            </button>
            <button className="btn" disabled={busy || uploads.busy}>
              {uploads.busy ? t("upload.wait") : t("common.save")}
            </button>
          </div>
        </div>
      </form>
    </Modal>
  );
}

function Check({ name, label, on }: { name: string; label: string; on: boolean }) {
  return (
    <label className="flex items-center gap-3 font-semibold sm:col-span-2">
      <input type="checkbox" name={name} defaultChecked={on} className="size-5 accent-brand" />
      {label}
    </label>
  );
}

/** Waktu UTC dari backend menjadi isi datetime-local, menurut jam di perangkat admin. */
function toInput(iso?: string | null): string {
  if (!iso) return "";
  const date = new Date(iso);
  return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16);
}
