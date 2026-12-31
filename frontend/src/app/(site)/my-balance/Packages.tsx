"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Purchase } from "@/lib/types";

/** Paket jam yang dimiliki: sisa jam dan tanggal hangusnya. */
export function Packages() {
  const t = useTranslations("packages");
  const f = useFormat();
  const [list, setList] = useState<Purchase[]>([]);
  useEffect(() => {
    api<Purchase[]>("/packages/mine")
      .then((data) => setList(Array.isArray(data) ? data : []))
      .catch(() => undefined); // Saldo tetap tampil.
  }, []);
  if (list.length === 0) return null;
  return (
    <section className="glass-panel grid gap-3 p-6 sm:p-8" aria-label={t("mine")}>
      <h2 className="text-lg font-semibold">{t("mine")}</h2>
      <ul className="grid gap-3">
        {list.map((p) => (
          <li key={p.id} className="flex flex-wrap items-center justify-between gap-2">
            <p className="min-w-0 wrap-anywhere">
              <span dir="auto" className="block font-semibold">
                {p.name} · {p.space_title}
              </span>
              <span className="block text-sm">
                {p.status === "ACTIVE" ? t("left", { count: p.hours_total - p.hours_used, date: f.mediumDate(p.expires_at!) }) : t(`status-${p.status}`)}
                {p.refund_amount > 0 && ` · ${t("refunded", { amount: f.money(p.refund_amount, p.currency) })}`}
              </span>
            </p>
            {p.status === "PENDING" && p.payment_url && (
              <a href={p.payment_url} className="btn-quiet min-h-11 px-5">
                {t("continue")}
              </a>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
