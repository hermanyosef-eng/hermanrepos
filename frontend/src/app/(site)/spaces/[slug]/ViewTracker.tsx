"use client";

import { useEffect } from "react";
import { api } from "@/lib/api";

/** Mencatat satu kunjungan. Gagal mencatat tidak boleh mengganggu halaman. */
export function ViewTracker({ slug }: { slug: string }) {
  useEffect(() => {
    // Ditunda sebentar supaya kunjungan yang langsung ditutup tidak terhitung, dan effect ganda di mode dev tetap satu.
    const timer = setTimeout(() => {
      api(`/spaces/${encodeURIComponent(slug)}/views`, { method: "POST" }).catch(() => undefined);
    }, 500);
    return () => clearTimeout(timer);
  }, [slug]);
  return null;
}
