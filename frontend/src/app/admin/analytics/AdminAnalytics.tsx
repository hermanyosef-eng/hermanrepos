"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { Stats } from "@/app/owner/dashboard/Stats";
import { ChartCard, CurrencyTabs } from "@/components/charts/ChartCard";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Currency } from "@/lib/money";
import type { PlatformAnalytics } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";

const MAIN = "var(--brand)";

export function AdminAnalytics() {
  const t = useTranslations("analytics");
  const f = useFormat();
  const [list, setList] = useState<PlatformAnalytics[] | null>(null);
  const [picked, setPicked] = useState<Currency | null>(null);
  const load = useCallback(async () => setList(await api<PlatformAnalytics[]>("/admin/analytics")), []);
  const { error } = useAdminActions(load);
  if (!list) return error ? <FormError error={error} /> : <p role="status">{t("loading")}</p>;

  const data = list.find((x) => x.currency === picked) ?? list[0];
  const money = (n: number) => f.money(n, data.currency);
  return (
    <div className="grid grid-cols-1 gap-5 xl:grid-cols-2">
      <div className="grid gap-5 xl:col-span-2">
        <FormError error={error} />
        <CurrencyTabs list={list.map((x) => x.currency)} value={data.currency} onChange={setPicked} />
        <Stats
          items={[
            { label: t("gmv"), value: money(data.gmv), note: t("gmvNote") },
            { label: t("totalBookings"), value: f.number(data.success + data.cancelled), note: t("successVsCancelled", { success: f.number(data.success), cancelled: f.number(data.cancelled) }) },
            { label: t("voucherSubsidy"), value: money(data.voucher_subsidy), note: t("voucherSubsidyNote") },
            {
              label: t("voucherConversion"),
              value: f.percent(data.voucher_conversion_percent),
              note: t("voucherConversionNote", { success: f.number(data.voucher_success), attempts: f.number(data.voucher_attempts) }),
            },
          ]}
        />
      </div>
      <ChartCard
        className="xl:col-span-2"
        kind="area"
        title={t("gmvTrend")}
        note={t("lastSixMonths")}
        by={t("month")}
        empty={t("noBookings")}
        rows={data.months.map((m) => ({ label: f.monthShort(m.month), values: { gmv: m.gmv } }))}
        series={[{ key: "gmv", label: t("gmvShort"), color: MAIN }]}
        format={money}
        axis={f.compact}
      />
      <ChartCard
        kind="counts"
        title={t("bookingsByMonth")}
        note={t("lastSixMonths")}
        by={t("month")}
        empty={t("noBookings")}
        rows={data.months.map((m) => ({ label: f.monthShort(m.month), values: { success: m.success, cancelled: m.cancelled } }))}
        series={[
          { key: "success", label: t("success"), color: MAIN },
          { key: "cancelled", label: t("cancelled"), color: "var(--chart-cancelled)" },
        ]}
        format={f.number}
      />
      <ChartCard
        kind="bars"
        title={t("topVouchers")}
        note={t("topVouchersNote")}
        by={t("voucher")}
        empty={t("noVouchers")}
        rows={data.vouchers.map((v) => ({
          label: v.code,
          note: t("conversionOf", { percent: f.percent(v.conversion_percent), success: f.number(v.success), attempts: f.number(v.attempts) }),
          values: { success: v.success, failed: v.attempts - v.success },
        }))}
        series={[
          { key: "success", label: t("paidBookings"), color: MAIN },
          { key: "failed", label: t("unpaidCheckouts"), color: "var(--chart-muted)" },
        ]}
        format={f.number}
      />
    </div>
  );
}
