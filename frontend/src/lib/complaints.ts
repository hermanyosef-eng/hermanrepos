export type ComplaintStatus = "OPEN" | "AGREED" | "ESCALATED" | "RESOLVED" | "REJECTED" | "WITHDRAWN";

export interface Complaint {
  id: string;
  booking_id: string;
  space_title: string;
  start_time: string;
  currency: string;
  /** Bagian spaceowner dari booking itu: batas pengembalian. */
  max_amount: number;
  reason: string;
  evidence: string[];
  status: ComplaintStatus;
  proposed_amount: number;
  proposed_by: "customer" | "owner";
  history: { by: "customer" | "owner" | "admin" | "system"; action: "FILE" | "COUNTER" | "ACCEPT" | "ESCALATE" | "WITHDRAW" | "RESOLVED" | "REJECTED"; amount?: number; note?: string; at: string }[];
  amount: number;
  admin_note: string;
  role?: "customer" | "owner";
}

/** Komplain dibuka sejak check-in (atau sesi selesai) sampai dana cair, 3 hari sesudahnya. Server yang menentukan. */
export function canComplain(b: { status: string; paid_at?: string | null; checked_in_at: string | null; end_time: string }, now = Date.now()): boolean {
  const end = new Date(b.end_time).getTime();
  const release = Math.max(new Date(b.checked_in_at ?? b.end_time).getTime() + 3 * 86_400_000, end);
  return ["CONFIRMED", "CHECKED_IN", "COMPLETED"].includes(b.status) && !!b.paid_at && (!!b.checked_in_at || end <= now) && now < release;
}
