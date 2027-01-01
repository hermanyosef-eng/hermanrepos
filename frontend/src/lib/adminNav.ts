import { Activity, Banknote, BriefcaseBusiness, CalendarDays, CalendarX2, ChartColumn, FileText, FileWarning, Handshake, History, House, IdCard, Images, Landmark, LayoutDashboard, LifeBuoy, Newspaper, Route, Sparkles, Tags, TicketPercent, TrendingUp, UserPlus, Users, UsersRound } from "lucide-react";
import { isSuperadmin } from "./roles";
import type { Role } from "./types";

/** Menu sidebar admin. label dipakai juga sebagai judul halaman dan judul tab. Tanpa area berarti dikerjakan superadmin dan co-admin. */
export const ADMIN_NAV = [
  { href: "/admin", label: "meta.adminOverview", icon: LayoutDashboard },
  { href: "/admin/analytics", label: "meta.adminAnalytics", icon: TrendingUp, area: "operations" },
  { href: "/admin/highlights", label: "meta.adminHighlights", icon: Sparkles, area: "operations" },
  { href: "/admin/events", label: "meta.adminEvents", icon: CalendarDays, area: "operations" },
  { href: "/admin/banners", label: "meta.adminBanners", icon: Images, area: "operations" },
  { href: "/admin/spaces", label: "meta.adminSpaces", icon: House, area: "operations" },
  { href: "/admin/categories", label: "meta.adminCategories", icon: Tags, area: "operations" },
  { href: "/admin/users", label: "meta.users", icon: Users },
  { href: "/admin/verifications", label: "meta.adminKyc", icon: IdCard },
  { href: "/admin/talents", label: "meta.adminTalents", icon: UsersRound, area: "operations" },
  { href: "/admin/experiences", label: "meta.adminExperiences", icon: Route, area: "operations" },
  { href: "/admin/communities", label: "meta.adminCommunities", icon: Handshake, area: "operations" },
  { href: "/admin/invitations", label: "meta.adminInvitations", icon: UserPlus, area: "system" },
  { href: "/admin/cancellations", label: "meta.adminCancellations", icon: CalendarX2, area: "operations" },
  { href: "/admin/vouchers", label: "meta.adminVouchers", icon: TicketPercent, area: "operations" },
  { href: "/admin/payouts", label: "meta.adminPayouts", icon: Banknote, area: "operations" },
  { href: "/admin/reports", label: "meta.adminReports", icon: ChartColumn, area: "operations" },
  { href: "/admin/tax", label: "meta.adminTax", icon: Landmark, area: "operations" },
  { href: "/admin/tickets", label: "meta.adminTickets", icon: LifeBuoy, area: "operations" },
  { href: "/admin/blog", label: "meta.blogEditor", icon: Newspaper, area: "operations" },
  { href: "/admin/careers", label: "meta.adminCareers", icon: BriefcaseBusiness, area: "operations" },
  { href: "/admin/pages", label: "meta.sitePages", icon: FileText, area: "operations" },
  { href: "/admin/history", label: "meta.history", icon: History },
  { href: "/admin/logs", label: "meta.adminLogs", icon: FileWarning, area: "system" },
  { href: "/admin/metrics", label: "meta.adminMetrics", icon: Activity, area: "system" },
] as const;

export type AdminPage = (typeof ADMIN_NAV)[number];

/**
 * Superadmin mengurus user dan sistem, co-admin mengurus customer dan space owner. main adalah pekerjaan role itu sendiri; more adalah
 * bagian role lain, dilipat di bawahnya supaya tetap terjangkau saat darurat. Hak akses sebenarnya ditegakkan backend.
 */
export function adminNavFor(role: Role) {
  const own = isSuperadmin(role) ? "system" : "operations";
  const pages: readonly (AdminPage & { area?: "system" | "operations" })[] = ADMIN_NAV;
  return {
    main: pages.filter((p) => !p.area || p.area === own),
    more: pages.filter((p) => p.area && p.area !== own && (isSuperadmin(role) || p.href !== "/admin/invitations")),
  };
}

/** Halaman admin yang sedang dibuka. */
export const adminPage = (pathname: string): AdminPage => ADMIN_NAV.find((p) => p.href !== "/admin" && pathname.startsWith(p.href)) ?? ADMIN_NAV[0];
