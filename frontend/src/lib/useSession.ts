"use client";

import { useEffect, useState } from "react";
import { getSession } from "./api";
import type { Session } from "./types";

/** undefined = belum dibaca dari browser, null = belum login. */
export function useSession(): Session | null | undefined {
  const [session, set] = useState<Session | null>();
  useEffect(() => {
    const read = () => set(getSession());
    read();
    window.addEventListener("lockinspace:session", read);
    window.addEventListener("storage", read);
    return () => {
      window.removeEventListener("lockinspace:session", read);
      window.removeEventListener("storage", read);
    };
  }, []);
  return session;
}
