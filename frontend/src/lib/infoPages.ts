import type { BlogCategory } from "./types";

/** Halaman Markdown yang diedit di /admin/pages. FAQ & Help juga diedit di sana, tetapi sebagai daftar pertanyaan. */
export const SITE_PAGES = ["about-us", "privacy"] as const;

/** Halaman di footer. Isi career dari WordPress, atau dari messages (info.career). */
export const INFO_SLUGS = ["about-us", "faqs", "career", "privacy"] as const;

/** Tampil di /blog selama belum ada artikel. Isinya di messages: posts.*. */
export const DEFAULT_POSTS = [
  { slug: "cara-booking-ruang", date: "2026-12-25T09:00:00+07:00", category: "artikel" },
  { slug: "menyiapkan-foto-dan-video-ruang", date: "2026-12-25T08:00:00+07:00", category: "artikel" },
  { slug: "kategori-rooftop-dibuka", date: "2026-12-24T09:00:00+07:00", category: "pemberitahuan" },
] as const satisfies { slug: string; date: string; category: BlogCategory }[];
