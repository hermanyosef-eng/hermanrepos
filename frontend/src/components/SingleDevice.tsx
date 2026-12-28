"use client";

import { useEffect } from "react";
import { api, setSession, toApiError } from "@/lib/api";
import { isAdmin } from "@/lib/roles";
import { useSession } from "@/lib/useSession";

const EVERY_MS = 10_000;

/** Admin hanya boleh login di satu perangkat. Perangkat lama harus keluar tanpa menunggu diklik, jadi sesinya dicek berkala. */
export function SingleDevice() {
  const admin = isAdmin(useSession()?.user.role);
  useEffect(() => {
    if (!admin) return;
    const check = () =>
      void api("/users/me").catch((err: unknown) => {
        if (toApiError(err).status === 401) setSession(null);
      });
    check();
    const timer = setInterval(check, EVERY_MS);
    window.addEventListener("focus", check);
    return () => {
      clearInterval(timer);
      window.removeEventListener("focus", check);
    };
  }, [admin]);
  return null;
}
