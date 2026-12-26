"use client";

import { ChevronDown } from "lucide-react";
import { useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { isAdmin } from "@/lib/roles";
import type { User } from "@/lib/types";
import { useDismiss } from "@/lib/useDismiss";
import { usePendingRefunds } from "@/lib/usePendingRefunds";
import { AccountPanel } from "./AccountPanel";
import { Avatar } from "./Avatar";

/** Menu akun di navbar publik. */
export function AccountMenu({ user }: { user: User }) {
  const t = useTranslations();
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
        <span className="hidden max-w-32 truncate lg:block">{user.display_name ?? user.full_name}</span>
        <ChevronDown strokeWidth={1.5} className={`hidden size-4 shrink-0 transition-transform min-[360px]:block duration-300 ${open ? "rotate-180" : ""}`} aria-hidden />
      </button>
      {open && <AccountPanel user={user} pending={pending} onNavigate={close} />}
    </div>
  );
}
