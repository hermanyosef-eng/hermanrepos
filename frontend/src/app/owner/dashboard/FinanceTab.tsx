import Link from "next/link";
import { useTranslations } from "next-intl";
import { useRegionConfig } from "@/components/RegionConfig";
import { useFormat } from "@/lib/format";
import { PAYOUT_BADGE } from "@/lib/status";
import type { Finance } from "@/lib/types";
import { Stats, TABLE } from "./Stats";

const NOTHING = { total_revenue: 0, pending_payout: 0, total_refunded: 0 };

export function FinanceTab({ data }: { data: Finance }) {
  const t = useTranslations("owner");
  const common = useTranslations("common");
  const f = useFormat();
  const { currency: home } = useRegionConfig();
  return (
    <div className="grid gap-5">
      {(data.totals.length > 0 ? data.totals : [{ ...NOTHING, currency: home }]).map((x) => (
        <Stats
          key={x.currency}
          items={[
            { label: t("revenue"), value: f.money(x.total_revenue, x.currency), note: t("revenueNote") },
            { label: t("pendingPayout"), value: f.money(x.pending_payout, x.currency), note: t("pendingPayoutNote") },
            { label: t("refunds"), value: f.money(x.total_refunded, x.currency) },
          ]}
        />
      ))}
      {!data.kyc_verified && (
        <p className="flex flex-wrap items-center justify-between gap-3 rounded-2xl bg-amber-500/15 p-4 text-amber-900 dark:text-amber-200">
          {t("kycHold")}
          <Link href="/owner/onboarding" className="font-semibold underline underline-offset-4">
            {t("kycAction")}
          </Link>
        </p>
      )}
      {data.transactions.length === 0 ? (
        <p className="glass-panel p-6">{t("noTransactions")}</p>
      ) : (
        <div className="glass-panel overflow-x-auto p-3" tabIndex={0} role="region" aria-label={t("transactions")}>
          <table className={TABLE}>
            <thead>
              <tr>
                {[t("space"), t("customer"), t("session"), t("reference")].map((h) => (
                  <th key={h} scope="col">
                    {h}
                  </th>
                ))}
                <th scope="col" className="text-end">
                  {t("amount")}
                </th>
                <th scope="col">{t("payout")}</th>
              </tr>
            </thead>
            <tbody>
              {data.transactions.map((tx) => (
                <tr key={tx.booking_id}>
                  <td className="min-w-32 font-semibold">{tx.space_title}</td>
                  <td className="min-w-28">{tx.customer_name || "-"}</td>
                  <td className="min-w-52">{f.localTime(tx.start_time, tx.timezone)}, {common("hours", { count: tx.duration_hours })}</td>
                  <td className="max-w-40 truncate text-sm" title={tx.payment_ref ?? undefined}>
                    {tx.payment_ref ?? "-"}
                  </td>
                  <td className="text-end tabular-nums">{f.money(tx.amount, tx.currency)}</td>
                  <td>
                    <span className={PAYOUT_BADGE[tx.payout_status]}>{t(`payout${tx.payout_status}`)}</span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
