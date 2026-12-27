import type { Cancellation, KycStatus, MyBooking, PayoutStatus, Space, TicketStatus, Transaction } from "./types";

// Hijau = beres, amber = menunggu seseorang, rose = batal. Selain itu netral.
export const BOOKING_BADGE: Record<MyBooking["status"], string> = {
  PENDING_PAYMENT: "badge-warning",
  CONFIRMED: "badge-success",
  CHECKED_IN: "badge-success",
  CANCELLED: "badge-danger",
  COMPLETED: "badge",
};

export type SpaceStatus = "approved" | "pending" | "paused" | "inactive";

export const SPACE_BADGE: Record<SpaceStatus, string> = {
  approved: "badge-success",
  pending: "badge-warning",
  paused: "badge",
  inactive: "badge-danger",
};

/** Inactive: pernah disetujui lalu diturunkan admin, atau akun pemiliknya nonaktif. */
export const spaceStatus = (s: Pick<Space, "is_active" | "is_available" | "is_paused" | "approved_at">): SpaceStatus =>
  s.is_available ? "approved" : s.is_active && s.is_paused ? "paused" : s.is_active || s.approved_at ? "inactive" : "pending";

export const CANCELLATION_BADGE: Record<Cancellation["status"], string> = {
  PENDING_OWNER: "badge-warning",
  PENDING_CUSTOMER: "badge-warning",
  PENDING_ADMIN: "badge-warning",
  APPROVED: "badge-success",
  REJECTED: "badge",
};

export const PAYOUT_BADGE: Record<Transaction["payout_status"], string> = {
  HELD: "badge-warning",
  READY: "badge-success",
  REFUNDED: "badge-danger",
};

export const PAYOUT_REQUEST_BADGE: Record<PayoutStatus, string> = {
  PENDING: "badge-warning",
  PROCESSING: "badge-info",
  PAID: "badge-success",
  REJECTED: "badge-danger",
};

export const KYC_BADGE: Record<KycStatus, string> = {
  PENDING: "badge-warning",
  VERIFIED: "badge-success",
  REJECTED: "badge-danger",
};

export const TICKET_BADGE: Record<TicketStatus, string> = {
  OPEN: "badge-warning",
  IN_PROGRESS: "badge-info",
  RESOLVED: "badge-success",
  CLOSED: "badge",
};
