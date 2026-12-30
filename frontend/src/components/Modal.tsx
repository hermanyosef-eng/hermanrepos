"use client";

import { useEffect, useRef, type ReactNode } from "react";

/** Modal kaca. Elemen <dialog> sudah mengurus fokus, tombol Escape, dan mengunci halaman di belakangnya. */
/** wide: selebar layar mulai lg, untuk formulir panjang yang dibagi beberapa kolom. */
export function Modal({ title, onClose, wide, children }: { title: string; onClose: () => void; wide?: boolean; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    return () => dialog?.close();
  }, []);
  return (
    <dialog
      ref={ref}
      aria-labelledby="modal-title"
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      onClick={(e) => e.target === e.currentTarget && onClose()}
      className={`glass-panel m-auto max-h-[calc(100dvh-2rem)] w-[calc(100%-1.5rem)] max-w-xl overflow-y-auto bg-white/85 p-0 text-start text-ink transition-all duration-300 backdrop:bg-black/40 starting:translate-y-3 starting:opacity-0 dark:bg-zinc-900/85 dark:text-paper ${wide ? "lg:max-h-[calc(100dvh-1rem)] lg:max-w-none" : ""}`}
    >
      <div className={`grid gap-4 p-6 sm:p-8 ${wide ? "lg:gap-3 lg:px-6 lg:py-3" : ""}`}>
        <h2 id="modal-title">
          {title}
        </h2>
        {children}
      </div>
    </dialog>
  );
}
