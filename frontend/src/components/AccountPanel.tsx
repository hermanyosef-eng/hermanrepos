"use client";

import { ArrowLeftRight, Building2, CalendarDays, Check, Compass, LogOut, Newspaper, ShieldCheck, UserRound, Wallet, type LucideIcon } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { useTranslations } from "next-intl";
import { useLogout } from "@/lib/logout";
import { canOwnSpaces, isAdmin } from "@/lib/roles";
import type { User } from "@/lib/types";
import { Avatar } from "./Avatar";

const ITEM =
  "flex min-h-11 w-full items-center gap-3 rounded-2xl px-3 py-2 text-start font-semibold transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] disabled:opacity-45 dark:hover:bg-white/10";
const DIVIDER = "mt-2 border-t border-zinc-900/10 pt-2 dark:border-white/10";

interface Mode {
  href: string;
  icon: LucideIcon;
  label: "becomeOwner" | "switchToOwner" | "switchToCustomer" | "adminPortal" | "ownerView" | "customerView";
  current?: boolean;
}

/** Tujuan pindah mode menurut role dan halaman yang sedang dibuka. */
function modesFor(user: User, pathname: string): Mode[] {
  const area = /^\/(owner|admin)(\/|$)/.exec(pathname)?.[1];
  if (isAdmin(user.role))
    return [
      { href: "/admin", icon: ShieldCheck, label: "adminPortal", current: area === "admin" },
      { href: "/owner/spaces", icon: Building2, label: "ownerView", current: area === "owner" },
      { href: "/explore", icon: Compass, label: "customerView", current: !area },
    ];
  if (!canOwnSpaces(user)) return [{ href: "/become-spaceowner", icon: Building2, label: "becomeOwner" }];
  return [area === "owner" ? { href: "/explore", icon: ArrowLeftRight, label: "switchToCustomer" } : { href: "/owner/spaces", icon: ArrowLeftRight, label: "switchToOwner" }];
}

interface Props {
  user: User;
  /** Mode yang sedang dipakai, bukan role akunnya: admin juga bisa membuka area space owner. */
  badge?: string;
  /** Refund yang menunggu keputusan admin. */
  pending?: number;
  onNavigate: () => void;
}

/** Isi dropdown profil di navbar publik, admin, dan space owner. */
export function AccountPanel({ user, badge, pending = 0, onNavigate }: Props) {
  const t = useTranslations();
  const { busy, logout } = useLogout();
  const pathname = usePathname();
  const upgrade = !canOwnSpaces(user);

  const item = (href: string, Icon: LucideIcon, label: ReactNode, className = "") => (
    <Link href={href} className={`${ITEM} ${className}`} onClick={onNavigate}>
      <Icon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
      {label}
    </Link>
  );
  return (
    // Solid: blur di dalam navbar yang sudah blur tidak dirender browser, jadi teks di belakangnya akan tembus.
    <div
      id="menu-akun"
      className="glass-panel absolute end-0 top-full mt-3 max-h-[calc(100dvh-7rem)] w-72 max-w-full overflow-y-auto bg-white p-2 transition-all duration-300 sm:max-w-none starting:-translate-y-2 starting:opacity-0 dark:bg-zinc-900"
    >
      <div className="flex items-center gap-3 px-3 pt-2 pb-2">
        <Avatar name={user.full_name} url={user.avatar_url} size="md" />
        <div className="min-w-0">
          <p className="truncate font-semibold">{user.display_name ?? user.full_name}</p>
          <p dir="ltr" className="truncate text-sm text-zinc-500 rtl:text-end dark:text-zinc-400">{user.email}</p>
          {badge && <span className="badge-brand mt-1.5 py-0.5 text-xs">{badge}</span>}
        </div>
      </div>

      <div role="group" aria-labelledby="menu-mode" className={DIVIDER}>
        <p id="menu-mode" className="px-3 pb-1 text-sm text-zinc-500 dark:text-zinc-400">{t("nav.switchMode")}</p>
        {modesFor(user, pathname).map(({ href, icon: Icon, label, current }) => (
          <Link
            key={href}
            href={href}
            aria-current={current ? "true" : undefined}
            className={`${ITEM} ${upgrade ? "bg-brand/10 text-brand hover:bg-brand/20 dark:hover:bg-brand/20" : ""}`}
            onClick={onNavigate}
          >
            <Icon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
            <span className="min-w-0 flex-1">{t(`nav.${label}`)}</span>
            {label === "adminPortal" && pending > 0 && <span className="rounded-full bg-danger px-2 text-sm text-white" aria-hidden>{pending}</span>}
            {current && <Check className="size-5 shrink-0 text-brand" strokeWidth={1.75} aria-hidden />}
          </Link>
        ))}
      </div>

      <div role="group" aria-label={t("nav.groupAccount")} className={DIVIDER}>
        {/* Di ponsel sempit tempatnya di navbar dipakai ikon Pesan dan lonceng. */}
        {!badge && item("/explore", Compass, t("meta.explore"), "min-[390px]:hidden")}
        {!badge && item("/blog", Newspaper, t("meta.blog"), "min-[460px]:hidden")}
        {/* Hanya role customer yang bisa booking; customer yang juga space owner tetap ber-role customer. */}
        {!badge && user.role === "customer" && (
          <>
            {item("/my-bookings", CalendarDays, t("nav.myBookings"))}
            {item("/my-balance", Wallet, t("meta.myBalance"))}
          </>
        )}
        {item("/profile", UserRound, t("meta.profile"))}
      </div>

      <div className={DIVIDER}>
        <button type="button" className={ITEM} disabled={busy} onClick={logout}>
          <LogOut className="size-5 shrink-0 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
          {busy ? t("nav.signingOut") : t("nav.signOut")}
        </button>
      </div>
    </div>
  );
}
