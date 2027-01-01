"use client";

import { ThemeProvider } from "next-themes";
import type { ReactNode } from "react";

/**
 * Tema mengikuti pengaturan browser; tidak ada tombol ganti tema. storageKey baru supaya pilihan lama yang tersimpan diabaikan.
 * nonce mengizinkan skrip kecil next-themes yang memasang tema sebelum halaman tampil.
 */
export function Providers({ nonce, children }: { nonce?: string; children: ReactNode }) {
  return (
    <ThemeProvider nonce={nonce} attribute="class" defaultTheme="system" enableSystem storageKey="theme-system" disableTransitionOnChange>
      {children}
    </ThemeProvider>
  );
}
