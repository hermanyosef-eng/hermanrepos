"use client";

import { usePathname } from "next/navigation";
import { useEffect } from "react";
import { isPhone, routeFor } from "@/lib/mobile";

/**
 * Navigasi di dalam aplikasi tidak lewat pengalihan server, jadi alamatnya disesuaikan di sini: tautan ke /explore dari ponsel
 * tampil sebagai /m/explore. Halamannya tidak dimuat ulang.
 */
export function MobileRoute() {
  const pathname = usePathname();
  useEffect(() => {
    const wanted = routeFor(window.location.pathname, isPhone(navigator.userAgent));
    if (wanted) window.history.replaceState(null, "", wanted + window.location.search + window.location.hash);
  }, [pathname]);
  return null;
}
