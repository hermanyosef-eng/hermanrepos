"use client";

import { Compass, LogIn, Newspaper } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useSession } from "@/lib/useSession";
import { LanguageSwitcher } from "./LanguageSwitcher";
import { LogoLockinSpace } from "./LogoLockinSpace";
import { MessageBox } from "./MessageBox";
import { NotificationBell } from "./NotificationBell";
import { ProfileDropdown } from "./ProfileDropdown";
import { ThemeToggle } from "./ThemeToggle";

export function SiteHeader() {
  const session = useSession();
  const t = useTranslations();
  // Setelah login ikon Pesan dan lonceng mengambil tempat, jadi Explore dan Blog baru muncul di layar yang lebih lebar.
  const link =
    "min-h-11 items-center justify-center rounded-full px-2.5 font-semibold whitespace-nowrap transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] sm:px-4 dark:hover:bg-white/10";
  return (
    <header className="glass-pill sticky top-4 z-50 mx-auto mt-4 flex w-[calc(100%-1.5rem)] max-w-6xl items-center justify-between px-2 py-2 min-[360px]:gap-2 min-[360px]:ps-3 sm:w-[calc(100%-3rem)]">
      <Link href="/" aria-label={t("nav.home")}>
        <span className="hidden md:block">
          <LogoLockinSpace className="h-10" withWordmark />
        </span>
        <span className="md:hidden">
          <LogoLockinSpace className="h-10" />
        </span>
      </Link>
      <nav className="flex items-center sm:gap-1" aria-label={t("nav.main")}>
        {/* Di ponsel cukup ikon, supaya nama halaman yang panjang di bahasa lain tetap muat. */}
        <Link href="/explore" aria-label={t("meta.explore")} className={`${session ? "hidden min-[390px]:inline-flex" : "inline-flex"} ${link}`}>
          <Compass className="size-6 sm:hidden" strokeWidth={1.5} aria-hidden />
          <span className="max-sm:hidden">{t("meta.explore")}</span>
        </Link>
        <Link href="/blog" aria-label={t("meta.blog")} className={`hidden ${session ? "min-[460px]:inline-flex" : "min-[410px]:inline-flex"} ${link}`}>
          <Newspaper className="size-6 sm:hidden" strokeWidth={1.5} aria-hidden />
          <span className="max-sm:hidden">{t("meta.blog")}</span>
        </Link>
        {!session && (
          <Link href="/auth" aria-label={t("common.signIn")} className={`inline-flex ${link}`}>
            <LogIn className="size-6 min-[360px]:hidden rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
            <span className="max-[359px]:hidden">{t("common.signIn")}</span>
          </Link>
        )}
        {session && <MessageBox key={`pesan-${session.user.id}`} />}
        {session && <NotificationBell key={session.user.id} />}
        <div className="flex items-center gap-1">
          <LanguageSwitcher />
          <ThemeToggle />
        </div>
        {/* Di ujung, sama dengan top bar admin dan space owner. */}
        <ProfileDropdown />
      </nav>
    </header>
  );
}
