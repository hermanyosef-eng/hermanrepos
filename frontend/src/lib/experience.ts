import type { Currency } from "./money";

export const EXPERIENCE_CATEGORIES = ["walking-tour", "photo-walk", "culinary", "craft", "culture", "other"] as const;
export const EXPERIENCE_MODES = ["OPEN", "PRIVATE"] as const;
export type ExperienceMode = (typeof EXPERIENCE_MODES)[number];
export type ExperienceStatus = "DRAFT" | "PENDING_APPROVAL" | "PUBLISHED" | "PAUSED";

export interface ExperienceCardData {
  id: string;
  slug: string;
  title: string;
  summary: string;
  city: string;
  category: (typeof EXPERIENCE_CATEGORIES)[number];
  duration_minutes: number;
  cover_image_url: string;
  open_price_per_person: number | null;
  private_price_per_group: number | null;
  currency: Currency;
  next_date: string;
  next_time: string;
}

export interface ExperienceList {
  experiences: ExperienceCardData[];
  cities: string[];
  total_pages: number;
}

export interface ItineraryStep {
  time_label: string;
  stay_minutes?: number;
  title: string;
  description: string;
}

export interface ExperienceSlot {
  id: string;
  slot_date: string;
  start_time: string;
  end_time: string;
  booking_mode: ExperienceMode;
  capacity: number;
  booked_count: number;
  status: "AVAILABLE" | "FULL" | "CANCELLED";
}

export interface Experience extends Omit<ExperienceCardData, "next_date" | "next_time"> {
  description: string;
  meeting_point_text: string;
  meeting_space_id: string;
  latitude?: number | null;
  longitude?: number | null;
  community_id: string;
  included_items: string[];
  excluded_items: string[];
  gallery_urls: string[];
  max_group_size: number;
  timezone: string;
  status: ExperienceStatus;
  review_note: string;
  itinerary: ItineraryStep[];
  transport: string;
  activity_level: string;
  host_name: string;
  meeting_space: { id: string; name: string; slug: string } | null;
  community: { name: string; slug: string } | null;
  fee_label: string;
  slots?: ExperienceSlot[];
}

export interface ExperiencePrice {
  base_amount: number;
  platform_fee: number;
  tax_amount: number;
  total_amount: number;
  currency: Currency;
}

export interface ExperienceBooking extends ExperiencePrice {
  id: string;
  experience_slug: string;
  experience_title: string;
  city: string;
  meeting_point_text: string;
  slot_date: string;
  start_time: string;
  end_time: string;
  booking_mode: ExperienceMode;
  guests_count: number;
  payment_url: string;
  status: "PENDING_PAYMENT" | "PAID" | "CANCELLED" | "COMPLETED";
  refunded: boolean;
}

/** 180 → { h: 3, m: 0 } untuk teks "3 jam" atau "1 jam 30 mnt". */
export const durationParts = (minutes: number) => ({ h: Math.floor(minutes / 60), m: minutes % 60 });
