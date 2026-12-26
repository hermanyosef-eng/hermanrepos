import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { FinanceReport } from "@/lib/types";

/** Tier komisi owner sekarang, dan seberapa jauh ke tier berikutnya. */
export function TierCard({ tier }: { tier: NonNullable<FinanceReport["tiers"]>[number] }) {
  const t = useTranslations("reports");
  const f = useFormat();
  const money = (n: number) => f.money(n, tier.currency);
  const { next } = tier;
  const progress = next ? Math.min(100, (tier.revenue_30_days / next.min_monthly_revenue) * 100) : 100;
  return (
    <section className="glass-panel grid gap-4 p-6 sm:p-8">
      <div className="flex flex-wrap items-baseline justify-between gap-x-8 gap-y-2">
        <h2>{t("currentTier", { rate: f.percent(tier.commission_rate) })}</h2>
        <p>{t("revenue30", { amount: money(tier.revenue_30_days) })}</p>
      </div>
      <div
        role="progressbar"
        aria-label={t("tierProgress")}
        aria-valuenow={Math.round(progress)}
        aria-valuemin={0}
        aria-valuemax={100}
        className="h-3 overflow-hidden rounded-full bg-zinc-900/10 dark:bg-white/15"
      >
        <div className="h-full rounded-full bg-brand transition-all duration-300" style={{ width: `${progress}%` }} />
      </div>
      <p className="text-zinc-600 dark:text-zinc-300">
        {next
          ? t("nextTier", { amount: money(next.min_monthly_revenue - tier.revenue_30_days), rate: f.percent(next.commission_rate) })
          : t("topTier")}
      </p>
    </section>
  );
}
