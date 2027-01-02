"use client";

import {
  Building2,
  CalendarCheck,
  CalendarDays,
  ChartColumn,
  House,
  LayoutGrid,
  LogIn,
  Menu,
  QrCode,
  ReceiptText,
  Route,
  Search,
  Ticket,
  TicketPercent,
  Users,
  type LucideIcon,
} from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { toMobile } from "@/lib/mobile";
import { capabilities } from "@/lib/roles";
import { usePath } from "@/lib/usePath";
import { usePhone } from "@/lib/usePhone";
import { useSession } from "@/lib/useSession";

export type TabArea = "site" | "owner" | "admin";
type Tab = [href: string, label: "home" | "explore" | "bookings" | "event" | "promo" | "signIn" | "spaces" | "checkin" | "finance" | "dashboard" | "users" | "tickets" | "experience", Icon: LucideIcon];

const GUEST: Tab[] = [["/", "home", House], ["/explore", "explore", Search], ["/events", "event", CalendarDays], ["/promo", "promo", TicketPercent], ["/auth", "signIn", LogIn]];
const TABS: Record<TabArea, Tab[]> = {
  site: [["/", "home", House], ["/explore", "explore", Search], ["/events", "event", CalendarDays], ["/promo", "promo", TicketPercent], ["/my-bookings", "bookings", CalendarCheck]],
  owner: [["/owner/dashboard", "dashboard", ChartColumn], ["/owner/spaces", "spaces", Building2], ["/owner/checkin", "checkin", QrCode], ["/owner/finance", "finance", ReceiptText]],
  admin: [["/admin", "dashboard", LayoutGrid], ["/admin/users", "users", Users], ["/admin/spaces", "spaces", Building2], ["/admin/tickets", "tickets", Ticket]],
};

const ITEM = "flex min-h-14 min-w-0 flex-1 flex-col items-center justify-center gap-0.5 rounded-2xl px-0 text-xs font-semibold max-[360px]:text-[10px] transition-all duration-300 active:scale-[0.96]";

/** Navigasi ponsel: ikon di bawah layar, dalam jangkauan ibu jari. Di layar lebar tidak ditampilkan. onMenu membuka sidebar area kerja. */
export function TabBar({ area, onMenu }: { area: TabArea; onMenu?: () => void }) {
  const t = useTranslations("pwa");
  const path = usePath();
  const phone = usePhone();
  const session = useSession();
  let tabs = area === "site" && !session ? GUEST : TABS[area];
  // Mitra tanpa space tidak diberi tab space; isinya mengikuti jenis hostingnya.
  const caps = capabilities(session?.user);
  if (area === "owner" && caps.length > 0 && !caps.includes("spaces")) {
    tabs = [
      ...(caps.includes("events") ? ([["/owner/events", "event", CalendarDays]] as Tab[]) : []),
      ...(caps.includes("experiences") ? ([["/owner/experiences", "experience", Route]] as Tab[]) : []),
      ["/owner/finance", "finance", ReceiptText],
    ];
  }
  // Beranda dan ringkasan admin hanya aktif di alamatnya sendiri, bukan di semua halaman di bawahnya.
  const active = (href: string) => path === href || (href !== "/" && href !== "/admin" && path.startsWith(`${href}/`));
  return (
    <nav aria-label={t("tabs")} className="tabbar glass-panel fixed inset-x-2 bottom-[max(0.5rem,env(safe-area-inset-bottom))] z-40 flex gap-0.5 rounded-3xl bg-white! p-1 md:hidden dark:bg-zinc-900!">
      {tabs.map(([href, label, Icon]) => (
        <Link key={href} href={phone ? toMobile(href) : href} aria-current={active(href) ? "page" : undefined} className={`${ITEM} ${active(href) ? "bg-brand text-on-brand" : "text-zinc-600 dark:text-zinc-300"}`}>
          <Icon className="size-6 shrink-0" strokeWidth={1.75} aria-hidden />
          <span className="max-w-full truncate">{t(label)}</span>
        </Link>
      ))}
      {onMenu && (
        <button type="button" onClick={onMenu} className={`${ITEM} text-zinc-600 dark:text-zinc-300`}>
          <Menu className="size-6 shrink-0" strokeWidth={1.75} aria-hidden />
          <span className="max-w-full truncate">{t("menu")}</span>
        </button>
      )}
    </nav>
  );
}
