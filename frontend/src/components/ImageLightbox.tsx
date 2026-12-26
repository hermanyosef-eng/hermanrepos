"use client";

import { X } from "lucide-react";
import { useTranslations } from "next-intl";
import { useEffect, useRef } from "react";

/** Gambar selebar layar. <dialog> sudah mengurus fokus, tombol Escape, dan mengunci halaman di belakangnya. */
export function ImageLightbox({ src, alt, onClose }: { src: string; alt: string; onClose: () => void }) {
  const t = useTranslations("common");
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    return () => dialog?.close();
  }, []);
  return (
    <dialog
      ref={ref}
      aria-label={alt}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      onClick={onClose}
      className="m-auto max-h-none max-w-none bg-transparent p-0 transition-all duration-300 backdrop:bg-black/75 starting:scale-[0.98] starting:opacity-0"
    >
      <img src={src} alt={alt} className="max-h-[calc(100dvh-2rem)] max-w-[calc(100vw-2rem)] rounded-2xl object-contain" />
      <button
        type="button"
        aria-label={t("close")}
        onClick={onClose}
        className="fixed end-4 top-4 grid size-11 place-items-center rounded-full bg-black/70 text-white transition-all duration-300 hover:bg-black active:scale-[0.98]"
      >
        <X className="size-5" strokeWidth={1.75} aria-hidden />
      </button>
    </dialog>
  );
}
