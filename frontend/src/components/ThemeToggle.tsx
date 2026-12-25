"use client";

import { Moon, Sun } from "lucide-react";
import { useTranslations } from "next-intl";
import { useTheme } from "next-themes";

export function ThemeToggle() {
  const t = useTranslations("nav");
  const { resolvedTheme, setTheme } = useTheme();
  return (
    <button
      type="button"
      onClick={() => setTheme(resolvedTheme === "dark" ? "light" : "dark")}
      aria-label={t("theme")}
      className="grid size-11 place-items-center rounded-full bg-zinc-900/[0.05] transition-all duration-300 hover:bg-zinc-900/10 active:scale-[0.98] dark:bg-white/10 dark:hover:bg-white/20"
    >
      {/* Kedua ikon dirender dan dipilih lewat CSS agar tidak ada hydration mismatch. */}
      <Moon className="size-5 dark:hidden" strokeWidth={1.5} aria-hidden />
      <Sun className="hidden size-5 dark:block" strokeWidth={1.5} aria-hidden />
    </button>
  );
}
