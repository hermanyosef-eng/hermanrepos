"use client";

import { LogOut, UserRound, type LucideIcon } from "lucide-react";
import Link from "next/link";
import { useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { useLogout } from "@/lib/logout";
import { useDismiss } from "@/lib/useDismiss";
import { useSession } from "@/lib/useSession";
import { Avatar } from "./Avatar";

const ITEM =
  "flex min-h-11 w-full items-center gap-3 rounded-2xl px-4 py-2 text-start font-semibold transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] disabled:opacity-45 dark:hover:bg-white/10";

interface Props {
  /** Mode yang sedang dipakai, bukan role akunnya: admin juga bisa membuka area space owner. */
  badge: string;
  profileHref: string;
  profileLabel: string;
  /** Tautan ke website. Tidak ada di area space owner, yang punya tombol pindah mode di top bar. */
  back?: { label: string; icon: LucideIcon };
}

/** Menu akun di top bar admin dan space owner. */
export function DashboardMenu({ badge, profileHref, profileLabel, back }: Props) {
  const t = useTranslations();
  const user = useSession()?.user;
  const { busy, logout } = useLogout();
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const close = () => setOpen(false);
  useDismiss(open, root, trigger, close);

  if (!user) return null;
  return (
    // Di ponsel menu mengikuti lebar top bar, supaya tidak keluar layar.
    <div ref={root} className="shrink-0 sm:relative">
      <button
        ref={trigger}
        type="button"
        aria-expanded={open}
        aria-controls="menu-akun"
        aria-label={t("nav.accountMenu", { name: user.full_name })}
        onClick={() => setOpen(!open)}
        className="grid size-11 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
      >
        <Avatar name={user.full_name} url={user.avatar_url} />
      </button>
      {open && (
        // Solid: blur di dalam top bar yang sudah blur tidak dirender browser, jadi teks di belakangnya akan tembus.
        <div
          id="menu-akun"
          className="glass-panel absolute end-0 top-full mt-3 w-72 max-w-full bg-white p-2 transition-all duration-300 sm:max-w-none starting:-translate-y-2 starting:opacity-0 dark:bg-zinc-900"
        >
          <div className="mb-2 flex items-center gap-3 border-b border-zinc-900/10 px-3 pt-2 pb-4 dark:border-white/10">
            <Avatar name={user.full_name} url={user.avatar_url} size="md" />
            <div className="min-w-0">
              <p className="truncate font-semibold">{user.full_name}</p>
              <p dir="ltr" className="truncate text-sm text-zinc-500 rtl:text-end dark:text-zinc-400">{user.email}</p>
              <span className="badge-brand mt-1.5 py-0.5 text-xs">{badge}</span>
            </div>
          </div>
          <Link href={profileHref} className={ITEM} onClick={close}>
            <UserRound className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
            {profileLabel}
          </Link>
          {back && (
            <Link href="/" className={ITEM} onClick={close}>
              <back.icon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
              {back.label}
            </Link>
          )}
          <button type="button" className={ITEM} disabled={busy} onClick={logout}>
            <LogOut className="size-5 shrink-0 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
            {busy ? t("nav.signingOut") : t("nav.signOut")}
          </button>
        </div>
      )}
    </div>
  );
}
