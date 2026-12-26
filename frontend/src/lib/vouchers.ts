import type { Voucher } from "./types";

export type VoucherStatus = "active" | "scheduled" | "expired" | "usedUp" | "inactive";

export function voucherStatus(v: Pick<Voucher, "is_active" | "starts_at" | "ends_at" | "usage_limit" | "used_count">, now: number): VoucherStatus {
  if (v.ends_at && Date.parse(v.ends_at) <= now) return "expired";
  if (!v.is_active) return "inactive";
  if (v.usage_limit !== null && v.used_count >= v.usage_limit) return "usedUp";
  return v.starts_at && Date.parse(v.starts_at) > now ? "scheduled" : "active";
}

export const VOUCHER_BADGE: Record<VoucherStatus, string> = {
  active: "badge-success",
  scheduled: "badge-info",
  expired: "badge",
  usedUp: "badge-warning",
  inactive: "badge",
};
