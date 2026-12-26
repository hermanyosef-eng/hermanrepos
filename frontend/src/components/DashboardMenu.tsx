"use client";

import { useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { useDismiss } from "@/lib/useDismiss";
import { useSession } from "@/lib/useSession";
import { AccountPanel } from "./AccountPanel";
import { Avatar } from "./Avatar";

/** Menu akun di top bar admin dan space owner. */
export function DashboardMenu({ badge }: { badge: string }) {
  const t = useTranslations();
  const user = useSession()?.user;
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
      {open && <AccountPanel user={user} badge={badge} onNavigate={close} />}
    </div>
  );
}
