"use client";

import { Download, X } from "lucide-react";
import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";

const DISMISSED = "lockinspace.install-dismissed";

interface InstallEvent extends Event {
  prompt: () => Promise<void>;
}

/**
 * Ajakan memasang aplikasi. Ikut mengalir di halaman (tidak menutupi apa pun) dan hanya muncul di browser yang bisa memasang;
 * iOS memasangnya lewat menu Bagikan. Sekali ditutup tidak muncul lagi.
 */
export function InstallApp() {
  const t = useTranslations("pwa");
  const [prompt, setPrompt] = useState<InstallEvent | null>(null);
  useEffect(() => {
    const keep = (event: Event) => {
      if (localStorage.getItem(DISMISSED)) return;
      event.preventDefault();
      setPrompt(event as InstallEvent);
    };
    const done = () => setPrompt(null);
    window.addEventListener("beforeinstallprompt", keep);
    window.addEventListener("appinstalled", done);
    return () => {
      window.removeEventListener("beforeinstallprompt", keep);
      window.removeEventListener("appinstalled", done);
    };
  }, []);
  if (!prompt) return null;
  return (
    <div className="glass-pill mx-auto mb-4 flex w-fit max-w-[calc(100%-1.5rem)] items-center gap-1 p-1 md:hidden">
      <button type="button" className="btn gap-2" onClick={() => void prompt.prompt().then(() => setPrompt(null))}>
        <Download className="size-5 shrink-0" strokeWidth={1.75} aria-hidden />
        {t("install")}
      </button>
      <button
        type="button"
        aria-label={t("dismiss")}
        className="grid size-11 shrink-0 place-items-center rounded-full"
        onClick={() => {
          localStorage.setItem(DISMISSED, "1");
          setPrompt(null);
        }}
      >
        <X className="size-5" strokeWidth={1.5} aria-hidden />
      </button>
    </div>
  );
}
