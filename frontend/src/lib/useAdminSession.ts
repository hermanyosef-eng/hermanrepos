"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { isLeaving } from "./logout";
import { isAdmin } from "./roles";
import type { Session } from "./types";
import { useSession } from "./useSession";

/**
 * Sesi admin, atau null. Pengunjung lain sudah ditolak dengan 404 di server (lib/guard.ts), jadi pengalihan ke login
 * hanya terjadi kalau sesi admin berakhir saat halamannya sedang terbuka. RBAC data tetap ditegakkan backend.
 */
export function useAdminSession(): Session | null {
  const session = useSession();
  const router = useRouter();
  const allowed = isAdmin(session?.user.role);
  useEffect(() => {
    if (session !== undefined && !allowed && !isLeaving()) router.replace("/admin/login");
  }, [session, allowed, router]);
  return session && allowed ? session : null;
}
