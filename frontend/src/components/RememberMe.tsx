"use client";

import { useTranslations } from "next-intl";

/** Tanpa dicentang, sesi berakhir setelah 1 hari; dicentang, 30 hari. */
export function RememberMe({ checked, onChange }: { checked: boolean; onChange: (checked: boolean) => void }) {
  const t = useTranslations("common");
  return (
    <label className="flex min-h-11 items-center gap-2">
      <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} className="size-4.5 accent-brand" />
      {t("rememberMe")}
    </label>
  );
}
