"use client";

import { createContext, use, type ReactNode } from "react";
import type { ActiveLanguage } from "@/i18n/active";

const Context = createContext<ActiveLanguage>({ region: "ID", locale: "id" });

/** Negara dan bahasa yang dipilih server, dimuat sekali di app/layout.tsx. */
export function ActiveLanguageProvider({ value, children }: { value: ActiveLanguage; children: ReactNode }) {
  return <Context value={value}>{children}</Context>;
}

/** useLocale() adalah bahasa teksnya; ini bahasa yang dipilih, yang bisa saja belum punya terjemahan. */
export const useActiveLanguage = () => use(Context);
