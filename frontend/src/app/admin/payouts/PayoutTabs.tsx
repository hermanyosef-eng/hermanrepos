"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { PayoutQueue } from "./PayoutQueue";
import { WithdrawalQueue } from "./WithdrawalQueue";

const TABS = ["owner", "customer"] as const;

export function PayoutTabs() {
  const t = useTranslations("wallet");
  const [tab, setTab] = useState<(typeof TABS)[number]>("owner");
  return (
    <div className="grid gap-5">
      <div role="group" aria-label={t("tabs")} className="flex flex-wrap gap-2">
        {TABS.map((x) => (
          <button
            key={x}
            type="button"
            aria-pressed={tab === x}
            onClick={() => setTab(x)}
            className="glass-pill min-h-11 px-4 py-2 font-semibold transition-all duration-300 active:scale-[0.98] aria-pressed:bg-brand aria-pressed:text-on-brand"
          >
            {t(`tab-${x}`)}
          </button>
        ))}
      </div>
      {tab === "owner" ? <PayoutQueue /> : <WithdrawalQueue />}
    </div>
  );
}
