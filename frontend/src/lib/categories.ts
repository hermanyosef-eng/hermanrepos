import {
  Activity, BookOpen, Briefcase, Camera, ChefHat, Clapperboard, Drum, Dumbbell, Flower2, Gamepad2, GraduationCap, Guitar, Headphones, Laptop, LayoutGrid, Mic,
  Music, Palette, PartyPopper, Piano, Presentation, Scissors, Shapes, Shirt, Sofa, Store, Sun, Theater, Trees, Users, Video, Warehouse, type LucideIcon,
} from "lucide-react";
import { api } from "./api";
import type { Category } from "./types";

/** Kategori aktif dari backend, sumber tunggal di semua halaman. Di komponen client pakai useCategories(). */
export const getCategories = (highlighted = false) => api<Category[]>(`/categories${highlighted ? "?highlighted=true" : ""}`);

/** Slug kategori "Lainnya": selalu aktif dan selalu di urutan terakhir. */
export const OTHER = "other";

/** Ikon yang bisa dipilih admin. Kuncinya nama ikon yang tersimpan di database. */
export const CATEGORY_ICONS: Record<string, LucideIcon> = {
  music: Music, camera: Camera, mic: Mic, briefcase: Briefcase, theater: Theater, activity: Activity, scissors: Scissors, sun: Sun,
  users: Users, video: Video, clapperboard: Clapperboard, headphones: Headphones, guitar: Guitar, piano: Piano, drum: Drum, palette: Palette,
  "chef-hat": ChefHat, dumbbell: Dumbbell, "gamepad-2": Gamepad2, "book-open": BookOpen, "graduation-cap": GraduationCap, presentation: Presentation,
  laptop: Laptop, sofa: Sofa, store: Store, warehouse: Warehouse, shirt: Shirt, "flower-2": Flower2, trees: Trees, "party-popper": PartyPopper, shapes: Shapes,
};

export const categoryIcon = (name: string): LucideIcon => (Object.hasOwn(CATEGORY_ICONS, name) ? CATEGORY_ICONS[name] : LayoutGrid);

export interface CategoryStyle {
  /** Warna penuh: chip aktif dan badge di atas foto. */
  solid: string;
  /** Badge dengan latar lembut di atas kaca. */
  tint: string;
  /** Warna teks saja, untuk ikon dan harga. */
  text: string;
  /** Caption tile kecil di atas foto. Lebih pekat dari `tint` supaya teksnya tetap terbaca. */
  caption: string;
}

// Kunci = slug kategori bawaan. Ini hanya warnanya; daftar kategorinya ada di database. Warna dari docs/DESIGN.md bagian 3B, ditulis utuh supaya Tailwind menemukannya saat build.
// Teks di atas warna penuh memakai ink, kecuali violet, karena putih tidak cukup kontras di sana.
const STYLES: Record<string, CategoryStyle> = {
  "music-studio": {
    solid: "bg-[#CCFF00] text-[#09090B]",
    tint: "bg-lime-400/15 text-lime-700 dark:text-lime-300",
    text: "text-lime-700 dark:text-lime-300",
    caption: "bg-lime-100/90 dark:bg-lime-950/85",
  },
  "photo-studio": {
    solid: "bg-[#7C3AED] text-white",
    tint: "bg-violet-500/15 text-violet-700 dark:text-violet-300",
    text: "text-violet-700 dark:text-violet-300",
    caption: "bg-violet-100/90 dark:bg-violet-950/85",
  },
  podcast: {
    solid: "bg-[#0EA5E9] text-[#09090B]",
    tint: "bg-sky-500/15 text-sky-700 dark:text-sky-300",
    text: "text-sky-700 dark:text-sky-300",
    caption: "bg-sky-100/90 dark:bg-sky-950/85",
  },
  "meeting-room": {
    solid: "bg-[#F59E0B] text-[#09090B]",
    tint: "bg-amber-500/15 text-amber-700 dark:text-amber-300",
    text: "text-amber-700 dark:text-amber-300",
    caption: "bg-amber-100/90 dark:bg-amber-950/85",
  },
  "stage-performance": {
    solid: "bg-[#F43F5E] text-[#09090B]",
    tint: "bg-rose-500/15 text-rose-700 dark:text-rose-300",
    text: "text-rose-700 dark:text-rose-300",
    caption: "bg-rose-100/90 dark:bg-rose-950/85",
  },
  "dance-studio": {
    solid: "bg-[#14B8A6] text-[#09090B]",
    tint: "bg-teal-500/15 text-teal-700 dark:text-teal-300",
    text: "text-teal-700 dark:text-teal-300",
    caption: "bg-teal-100/90 dark:bg-teal-950/85",
  },
  "workshop-space": {
    solid: "bg-[#D946EF] text-[#09090B]",
    tint: "bg-fuchsia-500/15 text-fuchsia-700 dark:text-fuchsia-300",
    text: "text-fuchsia-700 dark:text-fuchsia-300",
    caption: "bg-fuchsia-100/90 dark:bg-fuchsia-950/85",
  },
  rooftop: {
    solid: "bg-[#F97316] text-[#09090B]",
    tint: "bg-orange-500/15 text-orange-700 dark:text-orange-300",
    text: "text-orange-700 dark:text-orange-300",
    caption: "bg-orange-100/90 dark:bg-orange-950/85",
  },
};

const FALLBACK: CategoryStyle = {
  solid: "bg-brand text-on-brand",
  tint: "bg-zinc-900/[0.06] dark:bg-white/10",
  text: "text-zinc-600 dark:text-zinc-300",
  caption: "bg-white/90 dark:bg-zinc-900/85",
};

/** Kategori baru yang belum punya warna memakai warna brand. */
export const categoryStyle = (slug: string): CategoryStyle => (Object.hasOwn(STYLES, slug) ? STYLES[slug] : FALLBACK);

const BUILT_IN_NAMES: Record<string, string> = {
  "music-studio": "Studio Musik",
  "photo-studio": "Studio Foto",
  podcast: "Podcast",
  "meeting-room": "Ruang Meeting",
  "stage-performance": "Ruang Pertunjukan",
  "dance-studio": "Studio Tari",
  "workshop-space": "Workshop",
  rooftop: "Rooftop",
  other: "Lainnya",
};

/** true kalau namanya masih nama bawaan, yang terjemahannya ada di messages. Nama yang diubah admin tampil apa adanya. */
export const hasBuiltInName = (slug: string, name: string) => Object.hasOwn(BUILT_IN_NAMES, slug) && BUILT_IN_NAMES[slug] === name;
