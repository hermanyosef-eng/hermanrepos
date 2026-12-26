"use client";

import { Compass, LogIn, Newspaper } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { canOwnSpaces } from "@/lib/roles";
import { useSession } from "@/lib/useSession";
import { AccountMenu } from "./AccountMenu";
import { LanguageSwitcher } from "./LanguageSwitcher";
import { LogoLockinSpace } from "./LogoLockinSpace";
import { MessageBox } from "./MessageBox";
import { ModeSwitch } from "./ModeSwitch";
import { NotificationBell } from "./NotificationBell";
import { ThemeToggle } from "./ThemeToggle";

export function SiteHeader() {
  const session = useSession();
  const t = useTranslations();
  // Tombol pindah mode butuh tempat: tautan menjadi ikon sampai layar lebar, dan di ponsel masuk ke menu akun.
  const owner = canOwnSpaces(session?.user);
  const icon = owner ? "size-6 lg:hidden" : "size-6 sm:hidden";
  const text = owner ? "max-lg:hidden" : "max-sm:hidden";
  // Setelah login ikon Pesan dan lonceng mengambil tempat, jadi Explore dan Blog baru muncul di layar yang lebih lebar.
  const link =
    "min-h-11 items-center justify-center rounded-full px-2.5 font-semibold whitespace-nowrap transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] sm:px-4 dark:hover:bg-white/10";
  return (
    <header className="glass-pill sticky top-4 z-50 mx-auto mt-4 flex w-[calc(100%-1.5rem)] max-w-6xl items-center justify-between px-2 py-2 min-[360px]:gap-2 min-[360px]:ps-3 sm:w-[calc(100%-3rem)]">
      <Link href="/" aria-label={t("nav.home")}>
        <span className={owner ? "hidden lg:block" : "hidden md:block"}>
          <LogoLockinSpace className="h-10" withWordmark />
        </span>
        <span className={owner ? "lg:hidden" : "md:hidden"}>
          <LogoLockinSpace className="h-10" />
        </span>
      </Link>
      <nav className="flex items-center sm:gap-1" aria-label={t("nav.main")}>
        {/* Di ponsel cukup ikon, supaya nama halaman yang panjang di bahasa lain tetap muat. */}
        <Link href="/explore" aria-label={t("meta.explore")} className={`${owner ? "hidden sm:inline-flex" : session ? "hidden min-[390px]:inline-flex" : "inline-flex"} ${link}`}>
          <Compass className={icon} strokeWidth={1.5} aria-hidden />
          <span className={text}>{t("meta.explore")}</span>
        </Link>
        <Link href="/blog" aria-label={t("meta.blog")} className={`hidden ${owner ? "sm:inline-flex" : session ? "min-[460px]:inline-flex" : "min-[410px]:inline-flex"} ${link}`}>
          <Newspaper className={icon} strokeWidth={1.5} aria-hidden />
          <span className={text}>{t("meta.blog")}</span>
        </Link>
        {session ? (
          <AccountMenu user={session.user} />
        ) : (
          <Link href="/auth" aria-label={t("common.signIn")} className={`inline-flex ${link}`}>
            <LogIn className="size-6 min-[360px]:hidden rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
            <span className="max-[359px]:hidden">{t("common.signIn")}</span>
          </Link>
        )}
        {owner && <ModeSwitch to="owner" />}
        {session && <MessageBox key={`pesan-${session.user.id}`} />}
        {session && <NotificationBell key={session.user.id} />}
        <div className={`flex items-center gap-1 ${owner ? "max-sm:hidden" : ""}`}>
          <LanguageSwitcher />
          <ThemeToggle />
        </div>
      </nav>
    </header>
  );
}
