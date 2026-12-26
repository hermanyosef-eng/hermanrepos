"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import type { Country } from "@/lib/address";
import { useFormat } from "@/lib/format";
import { DAYS, zoneLabel } from "@/lib/hours";
import type { OperatingHours } from "@/lib/types";
import { useCountry } from "./RegionConfig";

const HOURS = Array.from({ length: 25 }, (_, h) => `${String(h).padStart(2, "0")}:00`);

export const DEFAULT_HOURS: OperatingHours[] = DAYS.map((day) => ({ day_of_week: day, open_time: "09:00", close_time: "21:00" }));

interface Props {
  country: Country;
  hours: OperatingHours[];
  timezone: string;
  onHours: (hours: OperatingHours[]) => void;
  onTimezone: (tz: string) => void;
}

/** Waktu sekarang, diperbarui tiap 15 detik. */
function useNow() {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 15_000);
    return () => clearInterval(timer);
  }, []);
  return now;
}

/** Jadwal mingguan. Hari yang tidak dicentang berarti tutup. */
export function OperatingHoursEditor({ country, hours, timezone, onHours, onTimezone }: Props) {
  const t = useTranslations();
  const f = useFormat();
  const now = useNow();
  const { timezones } = useCountry(country);
  const zones = timezones.some((z) => z.value === timezone) ? timezones : [{ value: timezone, label: zoneLabel(timezone) }, ...timezones];
  const patch = (day: number, change: Partial<OperatingHours>) =>
    onHours(hours.map((h) => (h.day_of_week === day ? { ...h, ...change } : h)));

  return (
    <fieldset className="grid gap-2">
      <legend className="field-label mb-2">{t("spaces.hours")}</legend>
      <label className="flex items-center gap-3">
        {t("spaces.timezone")}
        <select value={timezone} onChange={(e) => onTimezone(e.target.value)} className="glass-input w-auto py-2">
          {zones.map((t) => (
            <option key={t.value} value={t.value}>
              {t.label}
            </option>
          ))}
        </select>
      </label>
      <p className="field-hint">{t("spaces.localNow", { time: f.localTime(now, timezone) })}</p>
      {DAYS.map((day) => {
        const name = f.dayName(day);
        const h = hours.find((x) => x.day_of_week === day);
        const options = (current: string, valid: (o: string) => boolean) =>
          // Jam dari API bisa memakai menit (misal 08:30), jadi nilai saat ini selalu ikut ditampilkan.
          [...new Set([...HOURS.filter(valid), current])].sort().map((o) => (
            <option key={o} value={o}>
              {f.clockText(o)}
            </option>
          ));
        return (
          <div key={day} className="flex min-h-11 flex-wrap items-center gap-2">
            <label className="flex w-28 items-center gap-2">
              <input
                type="checkbox"
                checked={!!h}
                onChange={(e) =>
                  onHours(
                    e.target.checked
                      ? [...hours, { day_of_week: day, open_time: "09:00", close_time: "21:00" }]
                      : hours.filter((x) => x.day_of_week !== day),
                  )
                }
                className="shrink-0 size-5 accent-brand"
              />
              {name}
            </label>
            {h ? (
              <span className="flex flex-wrap items-center gap-2">
                <select aria-label={t("spaces.openAt", { day: name })} value={h.open_time} onChange={(e) => patch(day, { open_time: e.target.value })} className="glass-input w-auto px-2 py-2">
                  {options(h.open_time, (o) => o < h.close_time)}
                </select>
                {t("spaces.to")}
                <select aria-label={t("spaces.closeAt", { day: name })} value={h.close_time} onChange={(e) => patch(day, { close_time: e.target.value })} className="glass-input w-auto px-2 py-2">
                  {options(h.close_time, (o) => o > h.open_time)}
                </select>
              </span>
            ) : (
              <span className="text-zinc-500 dark:text-zinc-400">{t("common.closed")}</span>
            )}
          </div>
        );
      })}
    </fieldset>
  );
}
