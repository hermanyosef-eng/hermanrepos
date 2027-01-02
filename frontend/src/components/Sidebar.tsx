import { ChevronDown, LogOut, type LucideIcon } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useLogout } from "@/lib/logout";
import { LanguageSwitcher } from "./LanguageSwitcher";
import { LogoLockinSpace } from "./LogoLockinSpace";

export interface SidebarItem {
  href: string;
  label: string;
  icon: LucideIcon;
  current: boolean;
  /** Yang menunggu tindakan. countLabel dibacakan sebagai pengganti angkanya. */
  count?: number;
  countLabel?: string;
}

export interface SidebarProps {
  /** Nama menu untuk pembaca layar. */
  label: string;
  home: { href: string; label: string };
  /** Role atau area yang sedang dipakai. */
  badge: string;
  items: SidebarItem[];
  /** Ajakan di bawah menu, lebih tenang daripada item menunya. */
  extra?: { href: string; label: string };
  /** Menu yang jarang dipakai role ini, dilipat di bawah menu utamanya. */
  more?: { label: string; items: SidebarItem[] };
  /** Tautan ke website dan tombol keluar di kaki sidebar. Tanpa ini sidebar hanya berisi menu; keluar lewat menu akun. */
  back?: { label: string; icon: LucideIcon };
  onNavigate?: () => void;
}

const ITEM =
  "flex min-h-11 w-full items-center gap-3 rounded-full px-4 py-2 text-start font-semibold transition-all duration-300 active:scale-[0.98] not-aria-[current=page]:hover:bg-zinc-900/[0.07] aria-[current=page]:bg-brand aria-[current=page]:text-on-brand dark:not-aria-[current=page]:hover:bg-white/10";

export function Sidebar({ label, home, badge, items, more, extra, back, onNavigate }: SidebarProps) {
  const t = useTranslations("nav");
  const { busy, logout } = useLogout();
  return (
    <div className="flex h-full flex-col gap-4">
      <div className="grid justify-items-start gap-3 px-1">
        <Link href={home.href} onClick={onNavigate} aria-label={home.label}>
          <LogoLockinSpace className="h-10" withWordmark />
        </Link>
        <span className="badge-shape bg-brand py-0.5 text-xs text-on-brand">{badge}</span>
      </div>

      <nav aria-label={label} className="-mx-1 min-h-0 flex-1 overflow-y-auto px-1 py-1">
        <Items items={items} onNavigate={onNavigate} />
        {more && more.items.length > 0 && (
          // key: terbuka sendiri saat halaman di dalamnya dibuka dari tempat lain.
          <details key={String(more.items.some((x) => x.current))} open={more.items.some((x) => x.current)} className="group mt-3 border-t border-zinc-900/10 pt-3 dark:border-white/10">
            <summary className={`${ITEM} cursor-pointer list-none [&::-webkit-details-marker]:hidden`}>
              <span className="min-w-0 flex-1 leading-tight">{more.label}</span>
              <ChevronDown className="size-5 shrink-0 transition-transform duration-300 group-open:rotate-180" strokeWidth={1.5} aria-hidden />
            </summary>
            <Items items={more.items} onNavigate={onNavigate} />
          </details>
        )}
      </nav>

      {extra && (
        <Link href={extra.href} onClick={onNavigate} className="px-4 text-sm font-semibold text-zinc-600 underline underline-offset-4 hover:text-zinc-900 dark:text-zinc-300 dark:hover:text-white">
          {extra.label}
        </Link>
      )}

      <div className={`relative grid gap-1 border-t border-zinc-900/10 pt-3 dark:border-white/10 ${back ? "" : onNavigate ? "sm:hidden" : "hidden"}`}>
        {back && (
          <>
            <Link href="/" onClick={onNavigate} className={ITEM}>
              <back.icon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
              <span className="min-w-0 flex-1 leading-tight">{back.label}</span>
            </Link>
            <button type="button" disabled={busy} onClick={logout} className={`${ITEM} disabled:opacity-45`}>
              <LogOut className="size-5 shrink-0 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
              {busy ? t("signingOut") : t("signOut")}
            </button>
          </>
        )}
        {/* Di layar yang lebih lebar keduanya ada di top bar. */}
        {onNavigate && (
          <div className="mt-2 flex items-center gap-2 px-2 sm:hidden">
            <LanguageSwitcher up />
          </div>
        )}
      </div>
    </div>
  );
}

function Items({ items, onNavigate }: Pick<SidebarProps, "items" | "onNavigate">) {
  return (
    <ul className="grid gap-1">
      {items.map(({ href, label, icon: Icon, current, count = 0, countLabel }) => (
        <li key={href}>
          <Link href={href} aria-current={current ? "page" : undefined} onClick={onNavigate} className={ITEM}>
            <Icon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
            <span className="min-w-0 flex-1 leading-tight">{label}</span>{" "}
            {count > 0 && (
              <span className="rounded-full bg-danger px-2 text-sm text-white" aria-label={countLabel}>
                {count}
              </span>
            )}
          </Link>
        </li>
      ))}
    </ul>
  );
}
