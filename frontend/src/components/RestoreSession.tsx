"use client";

import { useEffect } from "react";
import { getSession } from "@/lib/api";
import { restoreTokenCookie } from "@/lib/sessionCookie";

/**
 * Sesi yang dibuat sebelum ada cookie token, atau yang cookie-nya terhapus, membuat halaman private terbaca 403 atau 404.
 * Cookie dipasang lagi lalu halaman dimuat ulang sekali. Kalau cookie-nya sudah ada, penolakannya memang benar.
 */
export function RestoreSession() {
  useEffect(() => {
    const token = getSession()?.access_token;
    if (token && restoreTokenCookie(token)) window.location.reload();
  }, []);
  return null;
}
