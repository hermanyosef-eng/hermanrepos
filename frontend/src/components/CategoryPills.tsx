"use client";

import { useTranslations } from "next-intl";
import { categoryIcon, categoryStyle } from "@/lib/categories";
import type { Category } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";
import { Pills } from "./Pills";

interface Props {
  categories: Category[];
  /** Slug terpilih; kosong berarti semua kategori. */
  value: string;
  onChange: (slug: string) => void;
  className?: string;
}

/** Chip kategori. Yang aktif memakai warna penuh kategorinya, sisanya hanya ikon yang berwarna. */
export function CategoryPills({ categories, ...rest }: Props) {
  const t = useTranslations();
  const categoryName = useCategoryName();
  const items = [{ slug: "", name: t("common.all"), icon: "" }, ...categories].map((c) => ({ ...categoryStyle(c.slug), icon: categoryIcon(c.icon), value: c.slug, label: categoryName(c.slug, c.name) }));
  return <Pills label={t("categories.label")} items={items} {...rest} />;
}
