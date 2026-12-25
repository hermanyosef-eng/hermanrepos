import { CalendarDays, ChartNoAxesColumn, House, Wallet } from "lucide-react";

/** Menu sidebar space owner. Labelnya ada di messages: owner.tab-<id>. */
export const OWNER_NAV = [
  { id: "overview", href: "/owner/dashboard", icon: ChartNoAxesColumn },
  { id: "spaces", href: "/owner/spaces", icon: House },
  { id: "bookings", href: "/owner/dashboard?tab=bookings", icon: CalendarDays },
  { id: "finance", href: "/owner/dashboard?tab=finance", icon: Wallet },
] as const;

export type OwnerNavId = (typeof OWNER_NAV)[number]["id"];

/** Menu yang sedang dibuka, atau null di halaman profil yang tidak ada di sidebar. Tiga bagian dashboard dibedakan lewat ?tab=. */
export function ownerNavId(pathname: string, params: URLSearchParams): OwnerNavId | null {
  if (pathname === "/owner/profile") return null;
  if (pathname.startsWith("/owner/spaces")) return "spaces";
  const tab = params.get("tab");
  return tab === "bookings" || tab === "finance" ? tab : "overview";
}
