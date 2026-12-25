import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import { DAYS, dateIn, isAllDay, zoneLabel } from "@/lib/hours";
import type { Space } from "@/lib/types";

export function OperatingHoursTable({ space }: { space: Pick<Space, "timezone" | "operating_hours"> }) {
  const t = useTranslations();
  const f = useFormat();
  const today = new Date(`${dateIn(space.timezone)}T00:00:00Z`).getUTCDay();
  return (
    <section aria-labelledby="jam-operasional" className="glass-panel p-6">
      <h2 id="jam-operasional">
        {t("space.hoursTitle", { zone: zoneLabel(space.timezone) })}
      </h2>
      <dl className="mt-3">
        {DAYS.map((day) => {
          const hours = space.operating_hours.find((h) => h.day_of_week === day);
          const isToday = day === today;
          return (
            <div
              key={day}
              className={`flex justify-between rounded-2xl px-4 py-2 ${isToday ? `font-semibold ${hours ? "bg-emerald-500/15 text-emerald-800 dark:text-emerald-300" : "bg-zinc-900/[0.05] dark:bg-white/10"}` : ""}`}
            >
              <dt>
                {isToday ? t("space.today", { day: f.dayName(day) }) : f.dayName(day)}
              </dt>
              <dd className={hours || isToday ? "tabular-nums" : "text-zinc-500 dark:text-zinc-400"}>{!hours ? t("common.closed") : isAllDay(hours) ? t("space.open24") : f.range(hours)}</dd>
            </div>
          );
        })}
      </dl>
    </section>
  );
}
