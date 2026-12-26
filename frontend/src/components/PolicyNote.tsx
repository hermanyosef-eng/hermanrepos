"use client";

import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { BookingPolicy } from "@/lib/types";

/** Aturan reschedule dan pembatalan space, dibaca customer sebelum membayar. */
export function PolicyNote({ policy: p }: { policy: BookingPolicy }) {
  const t = useTranslations("policy");
  const f = useFormat();
  const free = p.cancel_free_days_before === 0 || p.late_cancel_penalty_percent === 0;
  return (
    <section aria-label={t("title")} className="grid gap-1 text-sm text-zinc-600 dark:text-zinc-300">
      <p>{t("lead")}</p>
      <p>{t("reschedule", { count: p.reschedule_deadline_days })}</p>
      <p>{free ? t("cancelFree") : t("cancel", { count: p.cancel_free_days_before, percent: f.percent(p.late_cancel_penalty_percent) })}</p>
      <p>{t("fees")}</p>
    </section>
  );
}
