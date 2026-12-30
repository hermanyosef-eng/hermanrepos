"use client";

import { CalendarClock } from "lucide-react";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { Promo } from "@/lib/types";

/** Tanggal mulai (kalau belum lewat atau memang diisi) dan tanggal berakhir sebuah promo. */
export function PromoPeriod({ promo }: { promo: Pick<Promo, "starts_at" | "ends_at"> }) {
  const t = useTranslations("promo");
  const f = useFormat();
  const parts = [
    promo.starts_at && t("from", { date: f.mediumDate(promo.starts_at) }),
    promo.ends_at ? t("until", { date: f.mediumDate(promo.ends_at) }) : t("noEnd"),
  ].filter(Boolean);
  return (
    <span className="inline-flex items-center gap-2">
      <CalendarClock className="size-4 shrink-0" strokeWidth={1.75} aria-hidden />
      <span>{parts.join(" · ")}</span>
    </span>
  );
}
