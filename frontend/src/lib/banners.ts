import type { AdminBanner, Banner } from "./types";

export type BannerStatus = "active" | "scheduled" | "expired" | "inactive";

export const isExpired = (b: Pick<Banner, "ends_at">, now: number) => b.ends_at !== null && Date.parse(b.ends_at) <= now;

export function bannerStatus(b: AdminBanner, now: number): BannerStatus {
  if (isExpired(b, now)) return "expired";
  if (!b.is_active) return "inactive";
  return b.starts_at && Date.parse(b.starts_at) > now ? "scheduled" : "active";
}

export const BANNER_BADGE: Record<BannerStatus, string> = {
  active: "badge-success",
  scheduled: "badge-info",
  expired: "badge-warning",
  inactive: "badge",
};
