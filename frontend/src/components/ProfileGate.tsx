"use client";

import { useRouter } from "next/navigation";
import { usePath } from "@/lib/usePath";
import { useEffect } from "react";
import { useSession } from "@/lib/useSession";

/** Akun baru dari Google atau Apple melengkapi username, WhatsApp, dan lokasi sebelum memakai halaman lain. */
export function ProfileGate() {
  const session = useSession();
  const pathname = usePath();
  const router = useRouter();
  // Syarat dan kebijakan privasi tetap bisa dibaca sebelum mengisi data.
  const open = pathname === "/complete-profile" || pathname.startsWith("/auth") || pathname.startsWith("/info/");
  const incomplete = session?.user.profile_completed === false && !open;
  useEffect(() => {
    if (incomplete) router.replace(`/complete-profile?next=${encodeURIComponent(pathname)}`);
  }, [incomplete, pathname, router]);
  return null;
}
