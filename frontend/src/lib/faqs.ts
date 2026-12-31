import { Banknote, CalendarCheck, CircleHelp, IdCard, Sparkles, Store, Undo2 } from "lucide-react";

/** value tersimpan di faq_items.category (daftar yang sama ada di models/faq.go); labelnya di messages: faq.category-<key>. */
export const FAQ_CATEGORIES = [
  { value: "Booking", key: "booking", icon: CalendarCheck },
  { value: "Payment", key: "payment", icon: Banknote },
  { value: "Cancellation & Refund", key: "refund", icon: Undo2 },
  { value: "Space Owner", key: "owner", icon: Store },
  { value: "Account & KYC", key: "account", icon: IdCard },
  { value: "Talent", key: "talent", icon: Sparkles },
  { value: "General", key: "general", icon: CircleHelp },
] as const;

export const FAQ_DEFAULT_CATEGORY = "General";

export const faqCategoryKey = (value: string) => (FAQ_CATEGORIES.find((c) => c.value === value) ?? FAQ_CATEGORIES[FAQ_CATEGORIES.length - 1]).key;

/** Satu pertanyaan di /info/faqs. */
export interface FaqEntry {
  id: string;
  category: string;
  question: string;
  /** HTML yang sudah disanitasi. */
  html: string;
  /** Jawaban sebagai teks, untuk pencarian. */
  text: string;
  image_url: string | null;
  locale?: string;
}

/** Benar kalau semua kata di query ada di salah satu teks. Aturannya sama dengan ?q= di GET /faqs. */
export function matchesFaq(query: string, ...texts: string[]): boolean {
  const text = texts.join("\n").toLocaleLowerCase();
  return query.toLocaleLowerCase().split(/\s+/).every((word) => text.includes(word));
}
