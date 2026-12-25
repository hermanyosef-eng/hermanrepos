"use client";

import { useEffect, useState } from "react";
import { api, getSession } from "./api";
import type { AdminNotifications } from "./types";

/** Dikirim setelah admin memutuskan sebuah refund. */
export const REFUNDS_CHANGED = "lockinspace:notifications";

/** Jumlah refund yang menunggu keputusan admin. Dimuat ulang saat key berubah atau ada yang diputuskan. */
export function usePendingRefunds(admin: boolean, key: unknown): number {
  const [count, setCount] = useState(0);
  useEffect(() => {
    if (!admin) return setCount(0);
    const load = () =>
      api<AdminNotifications>("/admin/notifications", { token: getSession()?.access_token })
        .then((n) => setCount(n.count))
        .catch(() => undefined); // Badge hanya pelengkap; halaman admin menampilkan error-nya sendiri.
    void load();
    window.addEventListener(REFUNDS_CHANGED, load);
    return () => window.removeEventListener(REFUNDS_CHANGED, load);
  }, [admin, key]);
  return count;
}
