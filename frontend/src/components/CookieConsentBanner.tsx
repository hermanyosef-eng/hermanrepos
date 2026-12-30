"use client";

import Link from "next/link";
import { useSyncExternalStore } from "react";
import { useTranslations } from "next-intl";
import { CONSENT_EVENT, readConsent, saveConsent } from "@/lib/cookieConsent";

function subscribe(update: () => void) {
  window.addEventListener(CONSENT_EVENT, update);
  window.addEventListener("storage", update);
  return () => {
    window.removeEventListener(CONSENT_EVENT, update);
    window.removeEventListener("storage", update);
  };
}

/** Tampil sampai pengunjung memilih. Di server dianggap sudah memilih, jadi banner tidak berkedip saat halaman dimuat. */
export function CookieConsentBanner() {
  const t = useTranslations("cookies");
  const chosen = useSyncExternalStore(subscribe, () => readConsent() !== null, () => true);
  if (chosen) return null;
  return (
    <section
      aria-label={t("title")}
      className="glass-panel fixed inset-x-3 bottom-[calc(0.75rem+var(--tabbar,0px)+env(safe-area-inset-bottom))] z-50 mx-auto grid max-w-3xl gap-4 bg-white/85 p-5 transition-all duration-300 sm:bottom-6 sm:flex sm:items-center sm:gap-6 sm:p-6 dark:bg-zinc-900/85 starting:translate-y-3 starting:opacity-0"
    >
      <p className="min-w-0 flex-1 text-sm">
        {t("text")}{" "}
        <Link href="/info/privacy" className="font-semibold underline underline-offset-4">
          {t("privacy")}
        </Link>
      </p>
      <div className="flex shrink-0 flex-wrap gap-2">
        <button type="button" className="btn-quiet min-h-11 flex-1 whitespace-nowrap" onClick={() => saveConsent("essential")}>
          {t("essential")}
        </button>
        <button type="button" className="btn min-h-11 flex-1 px-4 py-2 whitespace-nowrap" onClick={() => saveConsent("all")}>
          {t("all")}
        </button>
      </div>
    </section>
  );
}
