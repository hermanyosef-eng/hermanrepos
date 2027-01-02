"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";

/** "" berarti metodenya dipilih di halaman gateway. */
export type PayMethod = "" | "qris" | "va" | "card" | "balance";

const SIMULATION: PayMethod[] = ["qris", "va", "card", "balance"];

/** Metode bayar yang diterima backend. */
export function usePayMethods(enabled = true): PayMethod[] {
  const [methods, setMethods] = useState(SIMULATION);
  useEffect(() => {
    if (!enabled) return;
    api<{ methods: PayMethod[] }>("/bookings/methods")
      .then((res) => {
        if (Array.isArray(res?.methods)) setMethods(res.methods);
      })
      .catch(() => undefined);
  }, [enabled]);
  return methods;
}
