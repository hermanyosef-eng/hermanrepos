"use client";

import { X } from "lucide-react";
import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { api, ApiError } from "@/lib/api";
import type { Media, Space } from "@/lib/types";
import { checkMedia } from "@/lib/upload";
import { useSubmit } from "@/lib/useSubmit";
import { useUploads } from "@/lib/useUploads";
import { FormError } from "./FormError";
import { MediaPicker } from "./MediaPicker";

const MIN_IMAGES = 5;

/** Upload video dan foto untuk satu space. kept adalah media lama yang tetap dipakai. */
export function useSpaceMedia(token: string, kept: Media[] = []) {
  const t = useTranslations("spaces");
  const upload = useTranslations("upload");
  const video = useUploads<Media>("/provider/media", token, { check: (f) => checkMedia(f, "video") });
  const photos = useUploads<Media>("/provider/media", token, { check: (f) => checkMedia(f, "image") });
  const all = [...kept, ...video.results, ...photos.results];
  const media = [...all.filter((m) => m.media_type === "VIDEO"), ...all.filter((m) => m.media_type === "IMAGE")];

  /** null berarti lengkap dan siap dikirim. */
  function problem(): ApiError | null {
    const images = media.filter((m) => m.media_type === "IMAGE").length;
    const failed = video.failed + photos.failed;
    const missing: string[] = [];
    if (failed > 0) missing.push(upload("failedFiles", { count: failed }));
    if (media.length === images) missing.push(t("needVideo"));
    if (images < MIN_IMAGES) missing.push(t("needPhotos", { min: MIN_IMAGES, count: images }));
    return missing.length > 0 ? new ApiError(t("mediaMissing"), 422, missing) : null;
  }

  return {
    video,
    photos,
    media,
    problem,
    busy: video.busy || photos.busy,
    clear: () => {
      video.clear();
      photos.clear();
    },
  };
}

export type SpaceMedia = ReturnType<typeof useSpaceMedia>;

interface FieldsProps {
  value: SpaceMedia;
  /** Media lama yang masih dipakai, dengan tombol hapus di tiap item. */
  kept: Media[];
  onKept: (media: Media[]) => void;
}

export function SpaceMediaFields({ value, kept, onKept }: FieldsProps) {
  const t = useTranslations("spaces");
  const common = useTranslations("common");
  const images = kept.filter((m) => m.media_type === "IMAGE");
  const nameOf = (m: Media) => (m.media_type === "VIDEO" ? t("tourVideo") : t("photoNumber", { number: images.indexOf(m) + 1 }));
  return (
    <div className="grid grid-cols-1 gap-4">
      {kept.length > 0 && (
        <ul aria-label={t("currentMedia")} className="grid grid-cols-3 gap-2 sm:grid-cols-4">
          {kept.map((m) => (
            <li key={m.url} className="relative">
              {m.media_type === "VIDEO" ? (
                <video src={m.url} muted playsInline preload="metadata" className="aspect-square w-full rounded-2xl bg-ink object-cover" />
              ) : (
                <img src={m.url} alt={nameOf(m)} className="aspect-square w-full rounded-2xl object-cover" />
              )}
              <button
                type="button"
                aria-label={common("deleteItem", { name: nameOf(m) })}
                onClick={() => onKept(kept.filter((x) => x !== m))}
                className="absolute end-1.5 top-1.5 grid size-9 place-items-center rounded-full bg-ink/75 text-white backdrop-blur-md transition-all duration-300 hover:bg-danger active:scale-[0.98]"
              >
                <X className="size-4" strokeWidth={1.75} aria-hidden />
              </button>
            </li>
          ))}
        </ul>
      )}
      <MediaPicker label={t("pickVideo")} hint={t("videoHint")} accept="video/mp4,video/webm" uploads={value.video} />
      <MediaPicker label={t("pickPhotos")} hint={t("photosHint", { count: MIN_IMAGES })} accept="image/jpeg,image/png,image/webp" multiple uploads={value.photos} />
    </div>
  );
}

interface FormProps {
  space: Space;
  path: string;
  token: string;
  onSaved: () => Promise<void>;
}

/** Formulir foto dan video untuk space yang sudah ada, dipakai pemilik dan admin. */
export function MediaForm({ space, path, token, onSaved }: FormProps) {
  const t = useTranslations("spaces");
  const upload = useTranslations("upload");
  const [kept, setKept] = useState(space.media);
  const value = useSpaceMedia(token, kept);
  const { error, busy, run } = useSubmit(() => undefined);

  function submit(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      const problem = value.problem();
      if (problem) throw problem;
      await api(path, { method: "PUT", token, body: { media: value.media.map(({ media_type, url }) => ({ media_type, url })) } });
      await onSaved();
      return "";
    });
  }

  return (
    <form onSubmit={submit} className="grid grid-cols-1 gap-4">
      <SpaceMediaFields value={value} kept={kept} onKept={setKept} />
      <FormError error={error} />
      <button className="btn justify-self-start" disabled={busy || value.busy}>
        {value.busy ? upload("wait") : t("saveMedia")}
      </button>
    </form>
  );
}
