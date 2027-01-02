"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { dayLabel } from "@/lib/eventDates";
import type { ExperienceBooking } from "@/lib/experience";
import { useFormat } from "@/lib/format";

/** Dari hari sesinya sampai tiga hari sesudahnya, sebelum uangnya cair ke host. */
function reportable(b: ExperienceBooking) {
  const days = (Date.now() - new Date(`${b.slot_date}T00:00:00`).getTime()) / 86_400_000;
  return days >= 0 && days < 4;
}

/** Experience yang dibooking customer. */
export function MyExperiences() {
  const t = useTranslations("experience");
  const locale = useLocale();
  const f = useFormat();
  const [list, setList] = useState<ExperienceBooking[]>([]);

  useEffect(() => {
    api<ExperienceBooking[]>("/my-experiences")
      .then((data) => setList(Array.isArray(data) ? data : []))
      .catch(() => undefined); // Booking ruangan tetap tampil walau ini gagal dimuat.
  }, []);
  if (list.length === 0) return null;

  return (
    <section data-orders aria-label={t("mine")} className="grid gap-3">
      <h2 className="text-lg font-semibold">{t("mine")}</h2>
      <ul className="grid gap-3">
        {list.map((b) => (
          <li key={b.id} className="glass-panel flex flex-wrap items-center justify-between gap-3 p-5">
            <p className="min-w-0 wrap-anywhere">
              <Link href={`/experiences/${b.experience_slug}`} dir="auto" className="block font-semibold underline">
                {b.experience_title}
              </Link>
              <span className="block text-sm">
                {dayLabel(b.slot_date, locale)}, {b.start_time}–{b.end_time} · {t(`mode-${b.booking_mode}`)} · {t("people", { count: b.guests_count })}
              </span>
              <span dir="auto" className="block text-sm">
                {b.meeting_point_text}
              </span>
              <span className="block text-sm font-semibold">
                {f.money(b.total_amount, b.currency)} · {t(b.refunded ? "refunded" : `booking-${b.status}`)}
              </span>
            </p>
            {(b.status === "PAID" || b.status === "COMPLETED") && reportable(b) && (
              <Link href="/help/tickets" className="btn-quiet min-h-11 px-5">
                {t("reportNoShow")}
              </Link>
            )}
            {b.status === "PENDING_PAYMENT" && b.payment_url && (
              <a href={b.payment_url} className="btn min-h-11 px-5">
                {t("payNow")}
              </a>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
