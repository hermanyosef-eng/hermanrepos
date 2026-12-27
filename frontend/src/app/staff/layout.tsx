import type { ReactNode } from "react";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";
import { LogoLockinSpace } from "@/components/LogoLockinSpace";
import { ThemeToggle } from "@/components/ThemeToggle";

/** Portal staf berdiri sendiri: tanpa menu akun, karena stafnya tidak login. */
export default function StaffLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <header className="glass-pill sticky top-4 z-50 mx-auto mt-4 flex w-[calc(100%-1.5rem)] max-w-3xl items-center justify-between py-2 ps-4 pe-2">
        <LogoLockinSpace className="h-10" withWordmark />
        <div className="flex items-center gap-1">
          <LanguageSwitcher />
          <ThemeToggle />
        </div>
      </header>
      <main className="mx-auto w-full max-w-3xl flex-1 px-3 pt-8 pb-16">{children}</main>
    </>
  );
}
