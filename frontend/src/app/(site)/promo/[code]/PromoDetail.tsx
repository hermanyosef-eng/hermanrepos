"use client";

import { ArrowLeft, MapPin } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { PromoPeriod } from "@/components/PromoPeriod";
import { useFormat } from "@/lib/format";
import type { Promo } from "@/lib/types";
import { useVoucherRequirements } from "@/lib/useVoucherRequirements";
import { VoucherActions } from "./VoucherActions";

export function PromoDetail({ promo }: { promo: Promo }) {
  const t = useTranslations("promo");
  const freeItem = useTranslations("addons");
  const f = useFormat();
  const requirements = useVoucherRequirements();
  const image = promo.image_url || promo.spaces[0]?.image_url;
  const upcoming = !!promo.starts_at && new Date(promo.starts_at) > new Date();
  // Semua syaratnya dirangkum dari pengaturan voucher, jadi tidak bergantung pada teks yang ditulis pemiliknya.
  const rules = [
    promo.min_transaction > 0 && t("minSpend", { amount: f.money(promo.min_transaction, promo.currency) }),
    promo.max_discount_amount !== null && t("upTo", { amount: f.money(promo.max_discount_amount, promo.currency) }),
    ...requirements(promo, promo.room_names),
    promo.remaining !== null && t("remaining", { count: promo.remaining }),
    t("onePerBooking"),
  ].filter((x): x is string => !!x);

  return (
    <div className="grid grid-cols-1 gap-6">
      <Link href="/promo" className="btn-quiet min-h-11 w-fit gap-2 px-4">
        <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
        {t("all")}
      </Link>
      <article className="glass-panel overflow-hidden">
        {image && <img src={image} alt="" className="aspect-[2/1] max-h-80 w-full object-cover sm:aspect-[3/1]" />}
        <div className="grid gap-5 p-5 sm:p-8">
          <header className="grid gap-2">
            <p className="w-fit rounded-full bg-brand px-4 py-1 text-lg font-semibold text-on-brand">{[promo.discount_percent > 0 && t("off", { percent: f.percent(promo.discount_percent) }), promo.free_addon_name && freeItem("freeItem", { name: promo.free_addon_name })].filter(Boolean).join(" + ")}</p>
            <h1 dir="auto">{promo.name}</h1>
            <p>
              <PromoPeriod promo={promo} />
            </p>
            {upcoming && <p className="badge-warn w-fit">{t("soon")}</p>}
          </header>
          <VoucherActions code={promo.code} />
          {promo.description && (
            <p dir="auto" className="max-w-prose whitespace-pre-line wrap-anywhere">
              {promo.description}
            </p>
          )}
          <section className="grid gap-2">
            <h2>{t("requirements")}</h2>
            <ul className="grid list-disc gap-1 ps-5">
              {rules.map((r) => (
                <li key={r}>{r}</li>
              ))}
            </ul>
          </section>
          {promo.terms && (
            <section className="grid gap-1">
              <h2>{t("terms")}</h2>
              <p dir="auto" className="max-w-prose whitespace-pre-line wrap-anywhere text-zinc-600 dark:text-zinc-300">
                {promo.terms}
              </p>
            </section>
          )}
        </div>
      </article>
      <section className="grid grid-cols-1 gap-4">
        <h2>{t("spaces")}</h2>
        <ul className="grid gap-4 md:grid-cols-2">
          {promo.spaces.map((s) => (
            <li key={s.id} className="glass-panel flex overflow-hidden">
              <span className="relative w-28 shrink-0 bg-zinc-500/20 sm:w-36">{s.image_url && <img src={s.image_url} alt="" loading="lazy" className="absolute inset-0 size-full object-cover" />}</span>
              <div className="grid min-w-0 flex-1 gap-2 p-4">
                <h3 className="truncate">
                  <Link href={`/spaces/${s.slug}`}>{s.title}</Link>
                </h3>
                <p className="flex items-center gap-1 text-sm text-zinc-600 dark:text-zinc-300">
                  <MapPin className="size-4 shrink-0" strokeWidth={1.75} aria-hidden />
                  <span className="truncate">{s.city}</span>
                </p>
                <p className="text-sm font-semibold">{t("priceFrom", { price: f.money(s.price_from, s.currency) })}</p>
                <Link href={`/spaces/${s.slug}/book?voucher=${encodeURIComponent(promo.code)}`} className="btn min-h-11 w-fit px-5" aria-label={t("bookAt", { space: s.title })}>
                  {t("book")}
                </Link>
              </div>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}
