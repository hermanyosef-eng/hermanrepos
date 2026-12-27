import { Activity, Banknote, BriefcaseBusiness, CalendarX2, ChartColumn, FileText, FileWarning, House, IdCard, Images, LayoutDashboard, LifeBuoy, Newspaper, Sparkles, Tags, TicketPercent, TrendingUp, UserPlus, Users } from "lucide-react";
import { canInviteAdmin } from "./roles";
import type { Role } from "./types";

/** Menu sidebar admin. label dipakai juga sebagai judul halaman dan judul tab. */
export const ADMIN_NAV = [
  { href: "/admin", label: "meta.adminOverview", icon: LayoutDashboard },
  { href: "/admin/analytics", label: "meta.adminAnalytics", icon: TrendingUp },
  { href: "/admin/highlights", label: "meta.adminHighlights", icon: Sparkles },
  { href: "/admin/banners", label: "meta.adminBanners", icon: Images },
  { href: "/admin/spaces", label: "meta.adminSpaces", icon: House },
  { href: "/admin/categories", label: "meta.adminCategories", icon: Tags },
  { href: "/admin/users", label: "meta.users", icon: Users },
  { href: "/admin/kyc", label: "meta.adminKyc", icon: IdCard },
  { href: "/admin/invitations", label: "meta.adminInvitations", icon: UserPlus, allowed: canInviteAdmin },
  { href: "/admin/cancellations", label: "meta.adminCancellations", icon: CalendarX2 },
  { href: "/admin/vouchers", label: "meta.adminVouchers", icon: TicketPercent },
  { href: "/admin/payouts", label: "meta.adminPayouts", icon: Banknote },
  { href: "/admin/reports", label: "meta.adminReports", icon: ChartColumn },
  { href: "/admin/tickets", label: "meta.adminTickets", icon: LifeBuoy },
  { href: "/admin/blog", label: "meta.blogEditor", icon: Newspaper },
  { href: "/admin/careers", label: "meta.adminCareers", icon: BriefcaseBusiness },
  { href: "/admin/pages", label: "meta.sitePages", icon: FileText },
  { href: "/admin/logs", label: "meta.adminLogs", icon: FileWarning },
  { href: "/admin/metrics", label: "meta.adminMetrics", icon: Activity },
] as const;

export type AdminPage = (typeof ADMIN_NAV)[number];

export const adminNavFor = (role: Role) => ADMIN_NAV.filter((p) => !("allowed" in p) || p.allowed(role));

/** Halaman admin yang sedang dibuka. */
export const adminPage = (pathname: string): AdminPage => ADMIN_NAV.find((p) => p.href !== "/admin" && pathname.startsWith(p.href)) ?? ADMIN_NAV[0];
