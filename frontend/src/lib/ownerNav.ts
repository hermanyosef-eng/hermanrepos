import { CalendarDays, ChartNoAxesColumn, House, PartyPopper, Route, ScanLine, Star, Store, TicketPercent, TrendingUp, UtensilsCrossed, Wallet } from "lucide-react";

/** Menu sidebar space owner. Labelnya ada di messages: owner.tab-<id>. */
export const OWNER_NAV = [
  { id: "overview", href: "/owner/dashboard", icon: ChartNoAxesColumn },
  { id: "analytics", href: "/owner/analytics", icon: TrendingUp },
  { id: "spaces", href: "/owner/spaces", icon: House },
  { id: "addons", href: "/owner/addons", icon: UtensilsCrossed },
  { id: "bookings", href: "/owner/dashboard?tab=bookings", icon: CalendarDays },
  { id: "checkin", href: "/owner/checkin", icon: ScanLine },
  { id: "events", href: "/owner/events", icon: PartyPopper },
  { id: "experiences", href: "/owner/experiences", icon: Route },
  { id: "reviews", href: "/owner/reviews", icon: Star },
  { id: "vouchers", href: "/owner/vouchers", icon: TicketPercent },
  { id: "finance", href: "/owner/finance", icon: Wallet },
  { id: "profile", href: "/owner/profile", icon: Store },
] as const;

export type OwnerNavId = (typeof OWNER_NAV)[number]["id"];

/** Menu yang sedang dibuka. Dua bagian dashboard dibedakan lewat ?tab=. */
export function ownerNavId(pathname: string, params: URLSearchParams): OwnerNavId {
  for (const id of ["addons", "analytics", "spaces", "events", "experiences", "checkin", "reviews", "vouchers", "finance", "profile"] as const) if (pathname.startsWith(`/owner/${id}`)) return id;
  return params.get("tab") === "bookings" ? "bookings" : "overview";
}
