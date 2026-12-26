"use client";

import { ChevronDown } from "lucide-react";
import Link from "next/link";
import { useId, useRef, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { useLogout } from "@/lib/logout";
import { canOwnSpaces, isAdmin } from "@/lib/roles";
import type { User } from "@/lib/types";
import { useDismiss } from "@/lib/useDismiss";
import { usePendingRefunds } from "@/lib/usePendingRefunds";
import { Avatar } from "./Avatar";
import { LanguageSwitcher } from "./LanguageSwitcher";
import { ThemeToggle } from "./ThemeToggle";

const ITEM =
  "block w-full rounded-2xl px-4 py-2.5 text-start font-semibold transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10";

function Group({ label, children }: { label: string; children: ReactNode }) {
  const id = useId();
  return (
    <div role="group" aria-labelledby={id} className="pt-2">
      <p id={id} className="px-4 pb-0.5 text-[11px] font-semibold tracking-wider text-zinc-400 uppercase">
        {label}
      </p>
      {children}
    </div>
  );
}

export function AccountMenu({ user }: { user: User }) {
  const t = useTranslations();
  const { busy, logout } = useLogout();
  // Masuk ke dashboard lewat tombol pindah mode di navbar.
  const owner = canOwnSpaces(user);
  const [open, setOpen] = useState(false);
  const pending = usePendingRefunds(isAdmin(user.role), open);
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);

  const close = () => setOpen(false);
  useDismiss(open, root, trigger, close);

  return (
    // Di ponsel menu mengikuti lebar navbar, supaya tidak keluar layar.
    <div ref={root} className="sm:relative">
      <button
        ref={trigger}
        type="button"
        aria-expanded={open}
        aria-controls="menu-akun"
        aria-label={pending ? t("nav.accountMenuPending", { name: user.full_name, count: pending }) : t("nav.accountMenu", { name: user.full_name })}
        onClick={() => setOpen(!open)}
        className="flex items-center gap-2 rounded-full px-2 py-2 font-semibold min-[360px]:px-3 transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
      >
        <span className="relative">
          <Avatar name={user.full_name} url={user.avatar_url} size="xs" />
          {pending > 0 && (
            <span className="absolute -top-2 -end-2 min-w-5 rounded-full bg-danger px-1 text-center text-xs leading-5 text-white" aria-hidden>
              {pending}
            </span>
          )}
        </span>
        <span className="hidden max-w-32 truncate lg:block">{user.full_name}</span>
        <ChevronDown strokeWidth={1.5} className={`hidden size-4 shrink-0 transition-transform min-[360px]:block duration-300 ${open ? "rotate-180" : ""}`} aria-hidden />
      </button>
      {open && (
        // Solid: blur di dalam navbar yang sudah blur tidak dirender browser, jadi teks di belakangnya akan tembus.
        <div
          id="menu-akun"
          className="absolute top-full end-0 mt-3 flex max-h-[calc(100dvh-7rem)] w-64 flex-col rounded-[24px] border border-white/60 bg-white p-2 shadow-[0_16px_40px_rgb(0_0_0/0.15)] transition-all duration-300 starting:-translate-y-2 starting:opacity-0 dark:border-white/10 dark:bg-zinc-900"
        >
          <div className="min-h-0 flex-1 overflow-y-auto">
            <p className="truncate px-4 pt-2 pb-1 text-sm text-zinc-500 dark:text-zinc-400">{user.email}</p>
            {/* Di ponsel sempit tempatnya di navbar dipakai ikon Pesan atau tombol pindah mode. */}
            <Link href="/explore" className={`${ITEM} ${owner ? "sm:hidden" : "min-[390px]:hidden"}`} onClick={close}>
              {t("meta.explore")}
            </Link>
            {owner && (
              <Link href="/blog" className={`${ITEM} sm:hidden`} onClick={close}>
                {t("meta.blog")}
              </Link>
            )}
            {isAdmin(user.role) && (
              <Group label={t("nav.groupAdmin")}>
                <Link href="/admin" className={ITEM} onClick={close}>
                  {t("nav.adminPortal")}
                  {pending > 0 && <span className="ms-2 rounded-full bg-danger px-2 text-sm text-white">{pending}</span>}
                </Link>
              </Group>
            )}
            {/* Hanya role customer yang bisa booking; customer yang juga space owner tetap ber-role customer. */}
            {user.role === "customer" && (
              <Group label={t("nav.groupCustomer")}>
                <Link href="/my-bookings" className={ITEM} onClick={close}>
                  {t("nav.myBookings")}
                </Link>
                <Link href="/my-balance" className={ITEM} onClick={close}>
                  {t("meta.myBalance")}
                </Link>
              </Group>
            )}
            {!owner && (
              <Group label={t("nav.groupOwner")}>
                <Link href="/owner/onboarding" className={ITEM} onClick={close}>
                  {t("nav.becomeOwner")}
                </Link>
              </Group>
            )}
            <Group label={t("nav.groupAccount")}>
              <Link href={isAdmin(user.role) ? "/admin/profile" : "/profile"} className={ITEM} onClick={close}>
                {t("meta.profile")}
              </Link>
              <button type="button" className={`${ITEM} disabled:opacity-45`} disabled={busy} onClick={logout}>
                {busy ? t("nav.signingOut") : t("nav.signOut")}
              </button>
            </Group>
          </div>
          {owner && (
            <div className="relative mt-2 flex items-center gap-2 border-t border-zinc-900/10 px-2 pt-2 sm:hidden dark:border-white/10">
              <LanguageSwitcher up />
              <ThemeToggle />
            </div>
          )}
        </div>
      )}
    </div>
  );
}
