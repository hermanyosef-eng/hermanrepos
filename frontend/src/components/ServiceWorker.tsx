"use client";

import { useLocale } from "next-intl";
import { useEffect } from "react";

/** Hanya di build produksi: di development cache aset membuat perubahan tidak terlihat. */
export function ServiceWorker() {
  const locale = useLocale();
  useEffect(() => {
    if (process.env.NODE_ENV !== "production" || !("serviceWorker" in navigator)) return;
    navigator.serviceWorker
      .register("/sw.js")
      .then(() => navigator.serviceWorker.ready)
      // Halaman offline disimpan ulang supaya bahasanya mengikuti pilihan terakhir.
      .then((registration) => registration.active?.postMessage("refresh-offline"))
      .catch(() => {});
  }, [locale]);
  return null;
}
