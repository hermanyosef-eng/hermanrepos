"use client";

import { useEffect } from "react";
import { api, getSession, setSession } from "@/lib/api";
import { isLeaving } from "@/lib/logout";
import type { Session } from "@/lib/types";

const CHECK_MS = 60_000;

/**
 * Memperpanjang sesi superadmin selama ada tab LockinSpace yang terbuka, mulai dari separuh masa berlakunya. Role lain tetap masuk lagi
 * setelah sesinya habis. Batas atasnya (JWT_REFRESH_EXPIRES_IN sejak login) dijaga auth-service.
 */
export function SessionKeeper() {
  useEffect(() => {
    let busy = false;
    async function check() {
      const s = getSession();
      if (busy || isLeaving() || s?.user.role !== "superadmin") return;
      if ((s.expires_at ?? 0) - Date.now() > (s.expires_in * 1000) / 2) return;
      busy = true;
      try {
        const next = await api<Session>("/auth/session/renew", { method: "POST" });
        // Sesi bisa sudah ditutup selama menunggu jawaban.
        if (!isLeaving() && getSession()) setSession(next);
      } catch {
        // Dicoba lagi satu menit kemudian. Kalau sesinya memang sudah tidak berlaku, halaman admin yang meminta login lagi.
      } finally {
        busy = false;
      }
    }
    void check();
    const timer = setInterval(() => void check(), CHECK_MS);
    // Browser menahan timer di tab yang tersembunyi dan saat komputer tidur.
    const wake = () => void check();
    document.addEventListener("visibilitychange", wake);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", wake);
    };
  }, []);
  return null;
}
