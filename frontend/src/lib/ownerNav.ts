import { CalendarDays, ChartNoAxesColumn, House, ScanLine, Star, TicketPercent, TrendingUp, Wallet } from "lucide-react";

/** Menu sidebar space owner. Labelnya ada di messages: owner.tab-<id>. */
export const OWNER_NAV = [
  { id: "overview", href: "/owner/dashboard", icon: ChartNoAxesColumn },
  { id: "analytics", href: "/owner/analytics", icon: TrendingUp },
  { id: "spaces", href: "/owner/spaces", icon: House },
  { id: "bookings", href: "/owner/dashboard?tab=bookings", icon: CalendarDays },
  { id: "checkin", href: "/owner/checkin", icon: ScanLine },
  { id: "reviews", href: "/owner/reviews", icon: Star },
  { id: "vouchers", href: "/owner/vouchers", icon: TicketPercent },
  { id: "finance", href: "/owner/finance", icon: Wallet },
] as const;

export type OwnerNavId = (typeof OWNER_NAV)[number]["id"];

/** Menu yang sedang dibuka, atau null di halaman profil yang tidak ada di sidebar. Dua bagian dashboard dibedakan lewat ?tab=. */
export function ownerNavId(pathname: string, params: URLSearchParams): OwnerNavId | null {
  if (pathname === "/owner/profile") return null;
  for (const id of ["analytics", "spaces", "checkin", "reviews", "vouchers", "finance"] as const) if (pathname.startsWith(`/owner/${id}`)) return id;
  return params.get("tab") === "bookings" ? "bookings" : "overview";
}
