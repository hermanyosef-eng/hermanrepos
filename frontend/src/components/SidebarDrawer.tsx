"use client";

import { X } from "lucide-react";
import { useTranslations } from "next-intl";
import { useEffect, useRef, type ReactNode } from "react";

interface Props {
  label: string;
  onClose: () => void;
  children: ReactNode;
}

/** Sidebar untuk layar kecil. <dialog> sudah mengurus fokus, tombol Escape, dan mengunci halaman di belakangnya. */
export function SidebarDrawer({ label, onClose, children }: Props) {
  const t = useTranslations("nav");
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    return () => dialog?.close();
  }, []);
  return (
    <dialog
      ref={ref}
      aria-label={label}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      onClick={(e) => e.target === e.currentTarget && onClose()}
      className="glass-panel fixed start-0 top-0 my-3 ms-3 me-auto h-[calc(100dvh-1.5rem-env(safe-area-inset-top)-env(safe-area-inset-bottom))] max-h-none w-72 max-w-[calc(100%-1.5rem)] overflow-visible bg-white/90 p-0 text-ink transition-all duration-300 backdrop:bg-black/40 lg:hidden starting:opacity-0 dark:bg-zinc-900/90 dark:text-paper starting:-translate-x-6 rtl:starting:translate-x-6"
    >
      <div className="h-full p-4">
        {children}
        <button
          type="button"
          aria-label={t("closeMenu")}
          onClick={onClose}
          className="absolute end-3 top-3 grid size-11 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
        >
          <X className="size-5" strokeWidth={1.5} aria-hidden />
        </button>
      </div>
    </dialog>
  );
}
