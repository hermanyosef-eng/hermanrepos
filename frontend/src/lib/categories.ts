import { Activity, Briefcase, Camera, LayoutGrid, Mic, Music, Scissors, Sun, Theater, type LucideIcon } from "lucide-react";

export interface CategoryStyle {
  icon: LucideIcon;
  /** Warna penuh: chip aktif dan badge di atas foto. */
  solid: string;
  /** Badge dengan latar lembut di atas kaca. */
  tint: string;
  /** Warna teks saja, untuk ikon dan harga. */
  text: string;
  /** Caption tile kecil di atas foto. Lebih pekat dari `tint` supaya teksnya tetap terbaca. */
  caption: string;
}

// Kunci = slug kategori. Warna dari docs/DESIGN.md bagian 3B, ditulis utuh supaya Tailwind menemukannya saat build.
// Teks di atas warna penuh memakai ink, kecuali violet, karena putih tidak cukup kontras di sana.
const STYLES: Record<string, CategoryStyle> = {
  "music-studio": {
    icon: Music,
    solid: "bg-[#CCFF00] text-[#09090B]",
    tint: "bg-lime-400/15 text-lime-700 dark:text-lime-300",
    text: "text-lime-700 dark:text-lime-300",
    caption: "bg-lime-100/90 dark:bg-lime-950/85",
  },
  "photo-studio": {
    icon: Camera,
    solid: "bg-[#7C3AED] text-white",
    tint: "bg-violet-500/15 text-violet-700 dark:text-violet-300",
    text: "text-violet-700 dark:text-violet-300",
    caption: "bg-violet-100/90 dark:bg-violet-950/85",
  },
  podcast: {
    icon: Mic,
    solid: "bg-[#0EA5E9] text-[#09090B]",
    tint: "bg-sky-500/15 text-sky-700 dark:text-sky-300",
    text: "text-sky-700 dark:text-sky-300",
    caption: "bg-sky-100/90 dark:bg-sky-950/85",
  },
  "meeting-room": {
    icon: Briefcase,
    solid: "bg-[#F59E0B] text-[#09090B]",
    tint: "bg-amber-500/15 text-amber-700 dark:text-amber-300",
    text: "text-amber-700 dark:text-amber-300",
    caption: "bg-amber-100/90 dark:bg-amber-950/85",
  },
  "stage-performance": {
    icon: Theater,
    solid: "bg-[#F43F5E] text-[#09090B]",
    tint: "bg-rose-500/15 text-rose-700 dark:text-rose-300",
    text: "text-rose-700 dark:text-rose-300",
    caption: "bg-rose-100/90 dark:bg-rose-950/85",
  },
  "dance-studio": {
    icon: Activity,
    solid: "bg-[#14B8A6] text-[#09090B]",
    tint: "bg-teal-500/15 text-teal-700 dark:text-teal-300",
    text: "text-teal-700 dark:text-teal-300",
    caption: "bg-teal-100/90 dark:bg-teal-950/85",
  },
  "workshop-space": {
    icon: Scissors,
    solid: "bg-[#D946EF] text-[#09090B]",
    tint: "bg-fuchsia-500/15 text-fuchsia-700 dark:text-fuchsia-300",
    text: "text-fuchsia-700 dark:text-fuchsia-300",
    caption: "bg-fuchsia-100/90 dark:bg-fuchsia-950/85",
  },
  rooftop: {
    icon: Sun,
    solid: "bg-[#F97316] text-[#09090B]",
    tint: "bg-orange-500/15 text-orange-700 dark:text-orange-300",
    text: "text-orange-700 dark:text-orange-300",
    caption: "bg-orange-100/90 dark:bg-orange-950/85",
  },
};

const FALLBACK: CategoryStyle = {
  icon: LayoutGrid,
  solid: "bg-brand text-on-brand",
  tint: "bg-zinc-900/[0.06] dark:bg-white/10",
  text: "text-zinc-600 dark:text-zinc-300",
  caption: "bg-white/90 dark:bg-zinc-900/85",
};

/** Kategori baru yang belum punya warna memakai warna brand. */
export const categoryStyle = (slug: string): CategoryStyle => STYLES[slug] ?? FALLBACK;
