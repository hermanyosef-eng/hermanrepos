"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Waiting } from "@/lib/types";

/** Antrean jadwal milik customer. */
export function Waitlist() {
  const t = useTranslations("waitlist");
  const common = useTranslations("common");
  const f = useFormat();
  const [list, setList] = useState<Waiting[]>([]);
  const load = useCallback(
    () =>
      api<Waiting[]>("/bookings/waitlist")
        .then((data) => setList(Array.isArray(data) ? data : []))
        .catch(() => undefined), // Daftar booking tetap tampil.
    [],
  );
  useEffect(() => {
    void load();
  }, [load]);
  if (list.length === 0) return null;
  return (
    <section className="glass-panel grid gap-3 p-6" aria-label={t("mine")}>
      <h2 className="text-lg font-semibold">{t("mine")}</h2>
      <ul className="grid gap-3">
        {list.map((w) => (
          <li key={w.id} className="flex flex-wrap items-center justify-between gap-2">
            <p className="min-w-0 wrap-anywhere">
              <span dir="auto" className="block font-semibold">
                {w.title}
              </span>
              <span className="block text-sm">
                {f.localTime(w.start_time, w.timezone)} · {common("hours", { count: w.hours })}
              </span>
              <span className="block text-sm font-semibold">{t(w.offered_at ? "offered" : "waiting")}</span>
            </p>
            <div className="flex gap-2">
              {w.offered_at && (
                <Link href={`/spaces/${w.slug}/book?room=${w.room_id}`} className="btn min-h-11 px-5">
                  {t("book")}
                </Link>
              )}
              <button
                type="button"
                className="btn-quiet min-h-11 px-5"
                onClick={() =>
                  void api(`/bookings/waitlist/${w.id}`, { method: "DELETE" })
                    .catch(() => undefined)
                    .then(load)
                }
              >
                {t("leave")}
              </button>
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}
