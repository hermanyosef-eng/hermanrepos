"use client";

import Link from "next/link";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FinanceReport } from "@/components/FinanceReport";
import { FormError } from "@/components/FormError";
import { useRegionConfig } from "@/components/RegionConfig";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Finance } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { Stats } from "../dashboard/Stats";
import { PayoutCard } from "./PayoutCard";

const NOTHING = { total_revenue: 0, pending_payout: 0, total_refunded: 0 };

export function OwnerFinance() {
  const t = useTranslations("owner");
  const complaints = useTranslations("complaints");
  const reports = useTranslations("reports");
  const f = useFormat();
  const { currency: home } = useRegionConfig();
  const [data, setData] = useState<Finance | null>(null);
  const load = useCallback(async () => setData(await api<Finance>("/owner/finance")), []);
  const { error } = useAdminActions(load);
  return (
    <div className="grid grid-cols-1 gap-10">
      <section className="grid grid-cols-1 gap-5">
        <h2>{reports("payouts")}</h2>
        <FormError error={error} />
        {!data && !error && <p role="status">{t("loading")}</p>}
        {data && !data.kyc_verified && (
          <p className="flex flex-wrap items-center justify-between gap-3 rounded-2xl bg-amber-500/15 p-4 text-amber-900 dark:text-amber-200">
            {t("kycHold")}
            <Link href="/owner/onboarding" className="font-semibold underline underline-offset-4">
              {t("kycAction")}
            </Link>
          </p>
        )}
        {data &&
          (data.totals.length > 0 ? data.totals : [{ ...NOTHING, currency: home }]).map((x) => (
            <Stats
              key={x.currency}
              items={[
                { label: t("revenue"), value: f.money(x.total_revenue, x.currency), note: t("revenueNote") },
                { label: t("pendingPayout"), value: f.money(x.pending_payout, x.currency), note: t("pendingPayoutNote") },
                { label: t("refunds"), value: f.money(x.total_refunded, x.currency) },
              ]}
            />
          ))}
      </section>
      <PayoutCard />
      <Link href="/complaints" className="btn-quiet min-h-11 justify-self-start">
        {complaints("title")}
      </Link>
      <section className="grid grid-cols-1 gap-5">
        <h2>{reports("title")}</h2>
        <FinanceReport role="owner" />
      </section>
    </div>
  );
}
