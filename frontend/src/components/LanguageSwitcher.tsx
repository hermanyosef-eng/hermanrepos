"use client";

import { Check } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useRef, useState, useTransition } from "react";
import { LOCALE_COOKIE } from "@/i18n/config";
import { getAvailableLocales, REGION_LANGUAGES, type RegionLocale } from "@/i18n/regions";
import { useDismiss } from "@/lib/useDismiss";
import { useActiveLanguage } from "./ActiveLanguage";

const ONE_YEAR = 60 * 60 * 24 * 365;

/** Hanya menawarkan bahasa negara pengunjung. up: menu terbuka ke atas selebar induknya, untuk kaki sidebar. Induknya harus relative. */
export function LanguageSwitcher({ up = false }: { up?: boolean }) {
  const t = useTranslations("nav");
  const { region, locale } = useActiveLanguage();
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [pending, startTransition] = useTransition();
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  useDismiss(open, root, trigger, () => setOpen(false));
  const current = REGION_LANGUAGES[locale];

  function choose(next: RegionLocale) {
    setOpen(false);
    trigger.current?.focus();
    if (next === locale) return;
    document.cookie = `${LOCALE_COOKIE}=${next}; path=/; max-age=${ONE_YEAR}; samesite=lax`;
    // refresh() hanya mengganti teks dari server. Isian pencarian, slot terpilih, dan alamat halaman tetap.
    startTransition(() => router.refresh());
  }

  return (
    // Di ponsel menu mengikuti lebar navbar, supaya tidak keluar layar.
    <div ref={root} className={up ? "" : "sm:relative"}>
      <button
        ref={trigger}
        type="button"
        aria-expanded={open}
        aria-controls="menu-bahasa"
        aria-busy={pending}
        aria-label={t("languageCurrent", { name: current.name })}
        onClick={() => setOpen(!open)}
        className="glass-pill grid size-11 place-items-center text-sm font-semibold transition-all duration-300 hover:bg-white/90 active:scale-[0.98] aria-busy:opacity-50 dark:hover:bg-white/15"
      >
        {current.label}
      </button>
      {open && (
        // Solid: blur di dalam navbar yang sudah blur tidak dirender browser, jadi teks di belakangnya akan tembus.
        <div
          id="menu-bahasa"
          role="group"
          aria-label={t("language")}
          className={`glass-panel absolute z-10 grid bg-white p-2 transition-all duration-300 starting:opacity-0 dark:bg-zinc-900 ${up ? "inset-x-0 bottom-full mb-2 starting:translate-y-2" : "end-0 top-full mt-3 w-60 starting:-translate-y-2"}`}
        >
          {getAvailableLocales(region).map((code) => (
            <button
              key={code}
              type="button"
              lang={code}
              aria-pressed={code === locale}
              onClick={() => choose(code)}
              className="flex min-h-11 items-center justify-between gap-3 rounded-2xl px-4 py-2 text-start font-semibold transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
            >
              {REGION_LANGUAGES[code].name}
              {code === locale && <Check className="size-5 shrink-0" strokeWidth={1.75} aria-hidden />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
