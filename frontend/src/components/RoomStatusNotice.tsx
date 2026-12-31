"use client";

import { useTranslations } from "next-intl";
import { closureOf } from "@/lib/closure";
import { useFormat } from "@/lib/format";
import type { Room } from "@/lib/types";

/** Label status ruangan beserta periode dan catatannya. Tidak tampil kalau ruangannya tersedia. */
export function RoomStatusNotice({ room, timeZone }: { room: Room; timeZone: string }) {
  const t = useTranslations("roomStatus");
  const f = useFormat();
  const closure = closureOf(room, timeZone);
  if (!closure) return null;
  const date = f.pillDate;
  return (
    <p role="status" className="rounded-2xl bg-amber-500/15 p-4 text-sm font-semibold wrap-anywhere text-amber-900 dark:text-amber-200">
      {t(closure.status)}
      {closure.from && !closure.now && ` · ${t("from", { date: date(closure.from) })}`}
      {closure.until && ` · ${t("until", { date: date(closure.until) })}`}
      {closure.note && <span dir="auto" className="block font-normal">{closure.note}</span>}
    </p>
  );
}
