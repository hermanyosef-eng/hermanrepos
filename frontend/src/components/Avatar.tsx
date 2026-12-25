"use client";

import { useState } from "react";

const SIZES = { xs: "size-7 text-xs", sm: "size-9 text-sm", md: "size-12 text-base", lg: "size-24 text-3xl" };

// Pastel satu warna dari palet kategori di docs/DESIGN.md. Ditulis utuh supaya Tailwind menemukannya saat build.
const PASTELS = [
  "from-violet-100 to-violet-200 text-violet-800 dark:from-violet-900 dark:to-violet-950 dark:text-violet-200",
  "from-sky-100 to-sky-200 text-sky-800 dark:from-sky-900 dark:to-sky-950 dark:text-sky-200",
  "from-amber-100 to-amber-200 text-amber-800 dark:from-amber-900 dark:to-amber-950 dark:text-amber-200",
  "from-rose-100 to-rose-200 text-rose-800 dark:from-rose-900 dark:to-rose-950 dark:text-rose-200",
  "from-teal-100 to-teal-200 text-teal-800 dark:from-teal-900 dark:to-teal-950 dark:text-teal-200",
  "from-lime-100 to-lime-200 text-lime-800 dark:from-lime-900 dark:to-lime-950 dark:text-lime-200",
];

/** Huruf pertama dari kata pertama dan terakhir. */
export function initials(name: string) {
  const words = name.trim().split(/\s+/);
  return [words[0], ...(words.length > 1 ? [words[words.length - 1]] : [])].map((w) => [...w][0] ?? "").join("").toUpperCase();
}

const pastel = (name: string) => PASTELS[[...name].reduce((sum, ch) => sum + (ch.codePointAt(0) ?? 0), 0) % PASTELS.length];

interface Props {
  name: string;
  url?: string | null;
  size?: keyof typeof SIZES;
}

/** Foto profil bulat, atau inisial kalau belum ada foto. Hiasan saja, karena namanya selalu tertulis di dekatnya. */
export function Avatar({ name, url, size = "sm" }: Props) {
  const [broken, setBroken] = useState<string | null>(null);
  const shape = `${SIZES[size]} shrink-0 rounded-full`;
  if (url && url !== broken) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={url} alt="" onError={() => setBroken(url)} className={`${shape} object-cover`} />;
  }
  return (
    <span aria-hidden className={`${shape} grid place-items-center bg-linear-to-br font-semibold ${pastel(name)}`}>
      {initials(name)}
    </span>
  );
}
