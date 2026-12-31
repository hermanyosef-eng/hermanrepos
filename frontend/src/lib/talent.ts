import type { Currency } from "./money";

export const TALENT_CATEGORIES = ["event-organizer", "photographer", "videographer", "sound-engineer", "mc-moderator", "photo-model", "gym-trainer", "other"] as const;
export type TalentCategory = (typeof TALENT_CATEGORIES)[number];
export type TalentStatus = "DRAFT" | "PENDING" | "PUBLISHED" | "REJECTED" | "HIDDEN";
export type JobStatus = "REQUESTED" | "CONFIRMED" | "COMPLETED" | "REJECTED" | "CANCELLED";

export interface TalentCardData {
  slug: string;
  name: string;
  headline: string;
  photo_url: string;
  categories: TalentCategory[];
  cities: string[];
  availability: "AVAILABLE" | "FULL";
  price_from: number;
  currency: Currency;
  verified: boolean;
  /** Poin dari ulasan customer; is_top berarti termasuk 20% tertinggi. */
  points: number;
  review_count: number;
  rating: number;
  is_top: boolean;
  is_certified: boolean;
}

export interface TalentPackage {
  id: string;
  title: string;
  description: string;
  price: number;
  currency: Currency;
  duration_hours: number;
}

export interface TalentDetail extends Omit<TalentCardData, "price_from" | "currency"> {
  id: string;
  bio: string;
  /** Akhir masa badge verified, null kalau belum pernah membeli. */
  verified_until: string | null;
  status: TalentStatus;
  rejection_reason?: string;
  packages: TalentPackage[];
  certificates: { id: string; title: string; issuer: string; status: "PENDING" | "APPROVED" | "REJECTED"; rejection_reason?: string; has_file: boolean }[];
  reviews: { name: string; rating: number; comment: string; updated_at: string }[];
  portfolio: { id: string; media_url: string; media_type: "IMAGE" | "LINK"; caption: string }[];
}

export interface TalentJob {
  id: string;
  talent_slug: string;
  title: string;
  price: number;
  currency: Currency;
  duration_hours: number;
  job_date: string;
  location: string;
  note: string;
  status: JobStatus;
  rejection_reason?: string;
  my_rating: number;
  my_comment: string;
  can_review: boolean;
  /** Kontak pihak lain baru terisi setelah job diterima. */
  other: { name: string; email?: string; phone?: string };
}

export interface TalentFee {
  currency: Currency;
  amount: number;
  min: number;
  max: number;
}
