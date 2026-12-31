import type { TicketCategory, TicketStatus } from "./types";

// Labelnya ada di messages: tickets.status* dan tickets.category-*.
export const STATUSES: TicketStatus[] = ["OPEN", "IN_PROGRESS", "RESOLVED", "CLOSED"];
export const CATEGORIES: TicketCategory[] = ["booking", "payment", "refund", "account", "talent", "other"];
