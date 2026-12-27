"use client";

import { ThemeProvider } from "next-themes";
import type { ReactNode } from "react";
import { SessionKeeper } from "./SessionKeeper";

/** nonce mengizinkan skrip kecil next-themes yang memasang tema sebelum halaman tampil. */
export function Providers({ nonce, children }: { nonce?: string; children: ReactNode }) {
  return (
    <ThemeProvider nonce={nonce} attribute="class" defaultTheme="system" enableSystem disableTransitionOnChange>
      <SessionKeeper />
      {children}
    </ThemeProvider>
  );
}
