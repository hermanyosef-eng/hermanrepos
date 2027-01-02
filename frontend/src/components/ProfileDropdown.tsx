"use client";

import { BriefcaseBusiness, UsersRound, Building2, CalendarDays, Check, Compass, LogOut, ShieldCheck, UserRound, Wallet, type LucideIcon, History } from "lucide-react";
import Link from "next/link";
import { usePath } from "@/lib/usePath";
import { useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { useLogout } from "@/lib/logout";
import { capabilities, HOSTING_HOME, isAdmin, isPartner } from "@/lib/roles";
import type { User } from "@/lib/types";
import { useDismiss } from "@/lib/useDismiss";
import { usePendingRefunds } from "@/lib/usePendingRefunds";
import { useSession } from "@/lib/useSession";
import { Avatar } from "./Avatar";

const ITEM =
  "flex min-h-11 w-full items-center gap-3 rounded-2xl px-3 py-2 text-start font-semibold transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] disabled:opacity-45 dark:hover:bg-white/10";
const DIVIDER = "mt-2 border-t border-zinc-900/10 pt-2 dark:border-white/10";

type Mode = "admin" | "owner" | "customer";
const MODE_BADGE = { admin: "nav.groupAdmin", owner: "nav.groupOwner", customer: "nav.groupCustomer" } as const;

/** Mode menurut halaman yang dibuka, bukan role akunnya: admin juga bisa membuka area space owner. */
function modeOf(user: User, pathname: string): Mode {
  const area = /^\/(owner|admin)(\/|$)/.exec(pathname)?.[1];
  if (area === "admin" && isAdmin(user.role)) return "admin";
  return area === "owner" && isPartner(user) ? "owner" : "customer";
}

/** Satu-satunya dropdown profil, dipakai navbar publik serta top bar admin dan space owner. Isinya hanya bergantung pada akun dan halaman. */
export function ProfileDropdown() {
  const user = useSession()?.user;
  return user ? <Dropdown user={user} /> : null;
}

function Dropdown({ user }: { user: User }) {
  const t = useTranslations();
  const pathname = usePath();
  const { busy, logout } = useLogout();
  const [open, setOpen] = useState(false);
  const admin = isAdmin(user.role);
  const pending = usePendingRefunds(admin, open);
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const close = () => setOpen(false);
  useDismiss(open, root, trigger, close);

  const mode = modeOf(user, pathname);
  const item = (href: string, Icon: LucideIcon, label: string, { target }: { target?: Mode } = {}) => {
    const current = target === mode;
    return (
      <Link href={href} aria-current={current ? "true" : undefined} className={ITEM} onClick={close}>
        <Icon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
        <span className="min-w-0 flex-1">{label}</span>
        {target === "admin" && pending > 0 && <span className="rounded-full bg-danger px-2 text-sm text-white" aria-hidden>{pending}</span>}
        {current && <Check className="size-5 shrink-0 text-brand" strokeWidth={1.75} aria-hidden />}
      </Link>
    );
  };

  return (
    // Di ponsel menu mengikuti lebar bar di atas halaman, supaya tidak keluar layar.
    <div ref={root} className="shrink-0 sm:relative">
      <button
        ref={trigger}
        type="button"
        aria-expanded={open}
        aria-controls="menu-akun"
        aria-label={pending ? t("nav.accountMenuPending", { name: user.full_name, count: pending }) : t("nav.accountMenu", { name: user.full_name })}
        onClick={() => setOpen(!open)}
        className="relative grid size-11 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
      >
        <Avatar name={user.full_name} url={user.avatar_url} />
        {pending > 0 && (
          <span className="absolute -top-0.5 -end-0.5 min-w-5 rounded-full bg-danger px-1 text-center text-xs leading-5 text-white" aria-hidden>
            {pending}
          </span>
        )}
      </button>
      {open && (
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
              <span className="badge-brand mt-1.5 py-0.5 text-xs">{t(MODE_BADGE[mode])}</span>
            </div>
          </div>

          <div role="group" aria-labelledby="menu-mode" className={DIVIDER}>
            <p id="menu-mode" className="px-3 pb-1 text-sm text-zinc-500 dark:text-zinc-400">{t("nav.switchMode")}</p>
            {admin && item("/admin", ShieldCheck, t("nav.adminPortal"), { target: "admin" })}
            {isPartner(user)
              ? item(HOSTING_HOME[capabilities(user)[0]], Building2, t("nav.groupOwner"), { target: "owner" })
              : item("/become-a-partner", Building2, t("nav.becomeOwner"))}
            {item("/explore", Compass, t("nav.customerView"), { target: "customer" })}
          </div>

          <div role="group" aria-label={t("nav.groupAccount")} className={DIVIDER}>
            {item("/my-bookings", CalendarDays, t("nav.myBookings"))}
            {item("/my-balance", Wallet, t("meta.myBalance"))}
            {!admin && item("/talent/dashboard", UsersRound, t("meta.talentDashboard"))}
            {!admin && item("/talent/jobs", BriefcaseBusiness, t("meta.talentJobs"))}
            {item("/profile", UserRound, t("meta.profile"))}
          {item("/history", History, t("meta.history"))}
          </div>

          <div className={DIVIDER}>
            <button type="button" className={ITEM} disabled={busy} onClick={logout}>
              <LogOut className="size-5 shrink-0 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
              {busy ? t("nav.signingOut") : t("nav.signOut")}
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
