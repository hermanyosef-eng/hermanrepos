"use client";

import { useEffect } from "react";
import { api, getSession, setSession, toApiError } from "@/lib/api";

/**
 * Dipasang di halaman 403 dan 404. Kalau cookie login sudah tidak ada atau tidak berlaku, data sesi di browser ikut dibuang,
 * supaya navbar tidak menampilkan akun yang sebenarnya sudah keluar.
 */
export function CheckSession() {
  useEffect(() => {
    if (!getSession()) return;
    api("/users/me").catch((err: unknown) => {
      if (toApiError(err).status === 401) setSession(null);
    });
  }, []);
  return null;
}
