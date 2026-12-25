import { useMessages, useTranslations } from "next-intl";
import type en from "../../messages/en.json";

type Slug = Exclude<keyof typeof en.categories, "label">;

/** Nama kategori menurut slug. Kategori baru yang belum diterjemahkan memakai nama dari database. */
export function useCategoryName() {
  const t = useTranslations("categories");
  const known = useMessages().categories;
  return (slug: string, name: string) => (slug in known && slug !== "label" ? t(slug as Slug) : name);
}
