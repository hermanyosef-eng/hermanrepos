"use client";

import type { ComponentProps } from "react";
import { useTranslations } from "next-intl";
import type { Category } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";

type Option = Pick<Category, "id" | "slug" | "name">;

interface Props extends ComponentProps<"select"> {
  categories: Category[];
  /** Space dikirim dengan ID kategori, room dengan slug-nya. */
  by: "id" | "slug";
  /** Kategori yang sekarang dipakai. Tetap ada di daftar walaupun sudah dinonaktifkan admin. */
  current?: Option;
}

export function CategorySelect({ categories, by, current, ...props }: Props) {
  const t = useTranslations("common");
  const categoryName = useCategoryName();
  const options: Option[] = current && !categories.some((c) => c[by] === current[by]) ? [...categories, current] : categories;
  return (
    <label className="field">
      {t("category")}
      <select required className="glass-input" {...props}>
        {options.map((c) => (
          <option key={c[by]} value={c[by]}>
            {categoryName(c.slug, c.name)}
          </option>
        ))}
      </select>
    </label>
  );
}
