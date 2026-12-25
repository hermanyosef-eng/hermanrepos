"use client";

import { useState } from "react";
import { api, getSession, setSession } from "./api";
import { announceUnread } from "./unread";

const TIMEOUT_MS = 3000;
let leaving = false;

/** true sejak logout() dipanggil sampai browser pindah halaman. Guard di sisi browser tidak boleh ikut mengalihkan halaman saat itu. */
export const isLeaving = () => leaving;

/**
 * Mencabut token di backend, menghapus sesi di browser, lalu memuat halaman utama dari awal.
 * Hard navigation dipakai supaya tidak ada state React, polling, atau cache Next.js yang tersisa.
 */
export async function logout(): Promise<void> {
  if (leaving) return;
  leaving = true;
  // Halaman yang dibuka lagi dengan tombol Back memakai modul yang sama.
  window.addEventListener("pageshow", () => (leaving = false), { once: true });
  const session = getSession();
  try {
    if (session) {
      await api("/auth/logout", {
        method: "POST",
        token: session.access_token,
        body: { refresh_token: session.refresh_token },
        signal: AbortSignal.timeout(TIMEOUT_MS),
      });
    }
  } catch {
    // Backend mati atau lambat tidak boleh menahan user. Sesi di browser tetap dihapus.
  } finally {
    setSession(null);
    announceUnread(0);
    window.location.assign("/");
  }
}

export function useLogout() {
  const [busy, setBusy] = useState(false);
  return {
    busy,
    logout: () => {
      setBusy(true);
      void logout();
    },
  };
}
