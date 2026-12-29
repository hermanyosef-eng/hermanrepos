"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { api, setSession, toApiError } from "@/lib/api";
import { isAdmin } from "@/lib/roles";
import { useSession } from "@/lib/useSession";
import { Modal } from "./Modal";

const EVERY_MS = 10_000;
/** Sama dengan ADMIN_IDLE_TIMEOUT bawaan di auth-service. Server tetap penentunya. */
const IDLE_MS = 15 * 60_000;
const WARN_MS = 60_000;
const PING_MS = 60_000;
/** Waktu aktivitas terakhir, dibagi antar tab supaya tab yang diam tidak memperingatkan selagi tab lain dipakai. */
const ACTIVE_KEY = "lockinspace.active";
const INPUTS = ["pointerdown", "keydown", "wheel", "touchstart", "mousemove"] as const;

const lastActive = () => Number(localStorage.getItem(ACTIVE_KEY)) || 0;

/**
 * Admin hanya boleh login di satu perangkat dan keluar setelah lama diam. Sesinya dicek berkala supaya perangkat keluar tanpa
 * menunggu diklik. Hanya gerakan user yang memperpanjang sesi; pengecekan berkala tidak.
 */
export function SingleDevice() {
  const t = useTranslations("code");
  const admin = isAdmin(useSession()?.user.role);
  const [warning, setWarning] = useState(false);

  useEffect(() => {
    if (!admin) return;
    let pinged = 0;
    localStorage.setItem(ACTIVE_KEY, String(Date.now()));
    const check = () => {
      setWarning(Date.now() - lastActive() > IDLE_MS - WARN_MS);
      void api("/users/me").catch((err: unknown) => {
        if (toApiError(err).status === 401) setSession(null);
      });
    };
    const active = () => {
      const now = Date.now();
      localStorage.setItem(ACTIVE_KEY, String(now));
      setWarning(false);
      if (now - pinged < PING_MS) return;
      pinged = now;
      void api("/auth/activity", { method: "POST" }).catch(() => undefined);
    };
    check();
    const timer = setInterval(check, EVERY_MS);
    window.addEventListener("focus", check);
    INPUTS.forEach((name) => window.addEventListener(name, active, { passive: true }));
    return () => {
      clearInterval(timer);
      window.removeEventListener("focus", check);
      INPUTS.forEach((name) => window.removeEventListener(name, active));
    };
  }, [admin]);

  if (!admin || !warning) return null;
  return (
    <Modal title={t("idleTitle")} onClose={() => setWarning(false)}>
      <p>{t("idleNote")}</p>
      {/* Klik tombol ini sendiri sudah tercatat sebagai aktivitas. */}
      <button type="button" className="btn justify-self-start" onClick={() => setWarning(false)}>
        {t("stay")}
      </button>
    </Modal>
  );
}
