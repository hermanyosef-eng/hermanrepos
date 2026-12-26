"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { ChartCard, CurrencyTabs } from "@/components/charts/ChartCard";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Currency } from "@/lib/money";
import type { Analytics } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { Stats } from "../dashboard/Stats";

const COLOR = "var(--brand)";

export function OwnerAnalytics() {
  const t = useTranslations("analytics");
  const f = useFormat();
  const [data, setData] = useState<Analytics | null>(null);
  const [picked, setPicked] = useState<Currency | null>(null);
  const load = useCallback(async () => setData(await api<Analytics>("/owner/analytics")), []);
  const { error } = useAdminActions(load);
  if (!data) return error ? <FormError error={error} /> : <p role="status">{t("loading")}</p>;

  const revenue = data.revenue.find((r) => r.currency === picked) ?? data.revenue[0];
  const money = (n: number) => f.money(n, revenue.currency);
  const rooms = [...data.rooms].sort((a, b) => b.occupancy_percent - a.occupancy_percent);
  return (
    <div className="grid grid-cols-1 gap-5 xl:grid-cols-2">
      <div className="grid gap-5 xl:col-span-2">
        <FormError error={error} />
        <CurrencyTabs list={data.revenue.map((r) => r.currency)} value={revenue.currency} onChange={setPicked} />
        <Stats
          items={[
            { label: t("revenueThisMonth"), value: money(revenue.this_month), note: t("revenueNote") },
            { label: t("occupancy"), value: f.percent(data.occupancy_percent), note: t("occupancyNote") },
            { label: t("bookedHours"), value: t("hours", { count: f.number(data.booked_hours) }), note: t("bookedHoursNote") },
          ]}
        />
      </div>
      <ChartCard
        className="xl:col-span-2"
        kind="columns"
        title={t("monthlyRevenue")}
        note={t("lastSixMonths")}
        by={t("month")}
        empty={t("noRevenue")}
        rows={revenue.months.map((m) => ({ label: f.monthShort(m.month), values: { revenue: m.revenue } }))}
        series={[{ key: "revenue", label: t("netRevenue"), color: COLOR }]}
        format={money}
        axis={f.compact}
      />
      <ChartCard
        kind="bars"
        title={t("occupancyByRoom")}
        note={t("thisMonth")}
        by={t("room")}
        empty={t("noOccupancy")}
        rows={rooms.map((r) => ({
          label: r.name,
          title: r.name === r.space_title ? r.name : `${r.name}, ${r.space_title}`,
          note: t("hoursOf", { booked: f.number(r.booked_hours), open: f.number(r.open_hours) }),
          values: { percent: r.occupancy_percent },
        }))}
        series={[{ key: "percent", label: t("occupancyShort"), color: COLOR }]}
        format={f.percent}
      />
      <ChartCard
        kind="counts"
        title={t("peakHours")}
        note={t("peakHoursNote")}
        by={t("startHour")}
        empty={t("noPeak")}
        rows={data.peak_hours.map((h) => {
          const hour = String(h.hour).padStart(2, "0");
          return { label: hour, title: f.clockText(`${hour}:00`), values: { bookings: h.bookings } };
        })}
        series={[{ key: "bookings", label: t("bookings"), color: COLOR }]}
        format={f.number}
      />
    </div>
  );
}
