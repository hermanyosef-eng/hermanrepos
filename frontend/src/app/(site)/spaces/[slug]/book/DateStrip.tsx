"use client";

import { CalendarDays } from "lucide-react";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import { dateIn, hoursOn } from "@/lib/hours";
import type { OperatingHours } from "@/lib/types";

const DAYS_SHOWN = 14;

interface Props {
  /** Tanggal pertama yang bisa dibooking; kosong sampai komponen terpasang di browser. */
  earliest: string;
  value: string;
  hours: OperatingHours[];
  timezone: string;
  onChange: (date: string) => void;
}

/** Hari ini dan dua minggu ke depan dalam satu baris. Hari ini tampil tetapi tidak bisa dipilih. Tanggal yang lebih jauh dibuka lewat kalender bawaan perangkat. */
export function DateStrip({ earliest, value, hours, timezone, onChange }: Props) {
  const t = useTranslations();
  const f = useFormat();
  const days = earliest ? Array.from({ length: DAYS_SHOWN + 1 }, (_, i) => dateIn(timezone, i)) : [];
  return (
    <div role="radiogroup" aria-labelledby="date-label" className="min-w-0">
      <div className="flex items-center justify-between gap-3">
        <span id="date-label" className="field-label">
          {t("booking.date")}
        </span>
        <span className="relative inline-flex min-h-11 items-center gap-2 rounded-full bg-zinc-900/[0.06] px-4 font-semibold transition-all duration-300 hover:bg-zinc-900/10 has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-brand dark:bg-white/10 dark:hover:bg-white/15">
          <CalendarDays size={18} strokeWidth={1.75} aria-hidden />
          {value ? f.pillDate(value) : t("booking.pickDate")}
          <input
            type="date"
            aria-label={t("booking.otherDate")}
            value={value}
            min={earliest}
            onClick={(e) => e.currentTarget.showPicker?.()}
            onChange={(e) => e.target.value && onChange(e.target.value)}
            className="absolute inset-0 size-full cursor-pointer opacity-0"
          />
        </span>
      </div>
      <div className="no-scrollbar -mx-5 mt-3 flex min-h-20 snap-x scroll-px-5 gap-1 overflow-x-auto px-5 sm:-mx-8 sm:scroll-px-8 sm:px-8">
        {days.map((d) => {
          const early = d < earliest;
          const closed = early || !hoursOn(hours, d);
          return (
            <label
              key={d}
              className={`group relative grid min-w-12 flex-1 lg:min-w-0 snap-start justify-items-center gap-1 rounded-2xl py-1 ${closed ? "cursor-not-allowed opacity-40" : "cursor-pointer"}`}
            >
              <input
                type="radio"
                name="booking-date"
                value={d}
                checked={d === value}
                disabled={closed}
                onChange={() => onChange(d)}
                aria-label={early ? t("booking.dateEarly", { date: f.longDate(d) }) : closed ? t("booking.dateClosed", { date: f.longDate(d) }) : f.longDate(d)}
                className="peer absolute inset-0 opacity-0"
              />
              <span aria-hidden className="text-sm whitespace-nowrap text-zinc-500 rtl:text-xs dark:text-zinc-400">
                {f.weekdayShort(d)}
              </span>
              <span
                aria-hidden
                className={`grid size-11 place-items-center rounded-full text-lg font-semibold transition-all duration-300 peer-checked:bg-brand peer-checked:text-on-brand peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brand ${
                  closed ? "line-through" : "group-hover:not-peer-checked:bg-zinc-900/[0.06] group-active:scale-[0.94] dark:group-hover:not-peer-checked:bg-white/10"
                }`}
              >
                {f.dayNumber(d)}
              </span>
            </label>
          );
        })}
      </div>
    </div>
  );
}
