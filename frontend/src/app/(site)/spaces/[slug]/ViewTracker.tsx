"use client";

import { useEffect } from "react";
import { api, getSession } from "@/lib/api";

/** Mencatat satu kunjungan. Gagal mencatat tidak boleh mengganggu halaman. */
export function ViewTracker({ slug }: { slug: string }) {
  useEffect(() => {
    // Ditunda sebentar supaya kunjungan yang langsung ditutup tidak terhitung, dan effect ganda di mode dev tetap satu.
    const timer = setTimeout(() => {
      const send = (token?: string) => api(`/spaces/${encodeURIComponent(slug)}/views`, { method: "POST", token });
      const token = getSession()?.access_token;
      // Token kedaluwarsa ditolak gateway; kunjungannya tetap dihitung sebagai pengunjung biasa.
      send(token).catch(() => (token ? send().catch(() => undefined) : undefined));
    }, 500);
    return () => clearTimeout(timer);
  }, [slug]);
  return null;
}
