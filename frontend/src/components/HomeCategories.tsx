"use client";

import { useRouter } from "next/navigation";
import type { Category } from "@/lib/types";
import { CategoryPills } from "./CategoryPills";

/** Kategori pilihan admin; menekannya membuka Explore yang sudah tersaring. */
export function HomeCategories({ categories }: { categories: Category[] }) {
  const router = useRouter();
  return (
    <CategoryPills
      categories={categories}
      value=""
      onChange={(slug) => router.push(slug ? `/explore?category=${encodeURIComponent(slug)}` : "/explore")}
      className="max-w-full [justify-content:safe_center] px-1 md:flex-wrap md:overflow-visible"
    />
  );
}
