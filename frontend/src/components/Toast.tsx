"use client";

import { CircleCheck, X } from "lucide-react";
import { useEffect, useRef } from "react";
import { useTranslations } from "next-intl";

const VISIBLE_MS = 8000;

/** Pesan sukses melayang yang hilang sendiri. */
export function Toast({ message, onClose }: { message: string | null; onClose: () => void }) {
  const t = useTranslations("common");
  const close = useRef(onClose);
  useEffect(() => {
    close.current = onClose;
  });
  useEffect(() => {
    if (!message) return;
    const timer = setTimeout(() => close.current(), VISIBLE_MS);
    return () => clearTimeout(timer);
  }, [message]);
  return (
    // Wadahnya selalu ada supaya pembaca layar mengumumkan isinya saat muncul.
    <div role="status" className="pointer-events-none fixed inset-x-3 bottom-[calc(1.5rem+var(--tabbar,0px)+env(safe-area-inset-bottom))] z-50 flex justify-center">
      {message && (
        <div className="glass-panel pointer-events-auto flex max-w-lg items-center gap-3 rounded-[24px] bg-white/90 py-2 ps-5 pe-2 font-semibold transition-all duration-300 starting:translate-y-3 starting:opacity-0 dark:bg-zinc-900/90">
          <CircleCheck className="size-5 shrink-0 text-emerald-700 dark:text-emerald-300" strokeWidth={1.75} aria-hidden />
          <p>{message}</p>
          <button
            type="button"
            aria-label={t("close")}
            onClick={onClose}
            className="grid size-11 shrink-0 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
          >
            <X className="size-5" strokeWidth={1.5} aria-hidden />
          </button>
        </div>
      )}
    </div>
  );
}
