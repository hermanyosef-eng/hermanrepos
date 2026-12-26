import { useTranslations } from "next-intl";
import type en from "../../messages/en.json";
import { hasBuiltInName } from "./categories";

type Slug = Exclude<keyof typeof en.categories, "label">;

/** Nama kategori. Nama bawaan diterjemahkan; kategori baru atau yang diganti namanya oleh admin memakai nama dari database. */
export function useCategoryName() {
  const t = useTranslations("categories");
  return (slug: string, name: string) => (hasBuiltInName(slug, name) ? t(slug as Slug) : name);
}
