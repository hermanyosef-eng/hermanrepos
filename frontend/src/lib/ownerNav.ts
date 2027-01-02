import type { Capability } from "./types";
import { CalendarDays, ChartNoAxesColumn, House, PartyPopper, Route, ScanLine, Star, Store, TicketPercent, TrendingUp, UtensilsCrossed, Wallet } from "lucide-react";

/** Menu sidebar mitra. Labelnya ada di messages: owner.tab-<id>. */
export const OWNER_NAV = [
  { id: "overview", href: "/owner/dashboard", icon: ChartNoAxesColumn, needs: "spaces" },
  { id: "analytics", href: "/owner/analytics", icon: TrendingUp, needs: "spaces" },
  { id: "spaces", href: "/owner/spaces", icon: House, needs: "spaces" },
  { id: "addons", href: "/owner/addons", icon: UtensilsCrossed, needs: "spaces" },
  { id: "bookings", href: "/owner/dashboard?tab=bookings", icon: CalendarDays, needs: "spaces" },
  { id: "checkin", href: "/owner/checkin", icon: ScanLine, needs: "spaces" },
  { id: "events", href: "/owner/events", icon: PartyPopper, needs: "events" },
  { id: "experiences", href: "/owner/experiences", icon: Route, needs: "experiences" },
  { id: "reviews", href: "/owner/reviews", icon: Star, needs: "spaces" },
  { id: "vouchers", href: "/owner/vouchers", icon: TicketPercent, needs: "spaces" },
  { id: "finance", href: "/owner/finance", icon: Wallet, needs: null },
  { id: "profile", href: "/owner/profile", icon: Store, needs: null },
] as const;

/** Menu yang sesuai jenis hosting akun. needs null berlaku untuk semua mitra. */
export const ownerNavFor = (caps: Capability[]) => OWNER_NAV.filter((item) => item.needs === null || caps.includes(item.needs));

export type OwnerNavId = (typeof OWNER_NAV)[number]["id"];

/** Menu yang sedang dibuka. Dua bagian dashboard dibedakan lewat ?tab=. */
export function ownerNavId(pathname: string, params: URLSearchParams): OwnerNavId {
  for (const id of ["addons", "analytics", "spaces", "events", "experiences", "checkin", "reviews", "vouchers", "finance", "profile"] as const) if (pathname.startsWith(`/owner/${id}`)) return id;
  return params.get("tab") === "bookings" ? "bookings" : "overview";
}
