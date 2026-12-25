"use client";

import { useEffect } from "react";

/** Menjalankan load sekarang, lalu berkala selama tab terlihat. load harus stabil (useCallback). key yang berubah memuat ulang saat itu juga. */
export function usePoll(load: () => Promise<void>, ms: number, key?: string) {
  useEffect(() => {
    const tick = () => {
      if (!document.hidden) void load();
    };
    void load();
    const timer = setInterval(tick, ms);
    document.addEventListener("visibilitychange", tick);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", tick);
    };
  }, [load, ms, key]);
}
