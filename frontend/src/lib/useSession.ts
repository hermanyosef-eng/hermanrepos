"use client";

import { useEffect, useState } from "react";
import { getSession } from "./api";
import type { Session } from "./types";

/** undefined = belum dibaca dari browser, null = belum login. */
export function useSession(): Session | null | undefined {
  const [session, set] = useState<Session | null>();
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>;
    const read = () => {
      const session = getSession();
      set(session);
      clearTimeout(timer);
      // Halaman yang dibiarkan terbuka ikut logout tepat saat sesinya habis.
      if (session?.expires_at) timer = setTimeout(read, Math.min(session.expires_at - Date.now() + 1000, 2 ** 31 - 1));
    };
    read();
    window.addEventListener("lockinspace:session", read);
    window.addEventListener("storage", read);
    return () => {
      clearTimeout(timer);
      window.removeEventListener("lockinspace:session", read);
      window.removeEventListener("storage", read);
    };
  }, []);
  return session;
}
