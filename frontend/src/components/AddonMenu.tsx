"use client";

import { useTranslations } from "next-intl";
import { AddonImage } from "@/components/AddonImage";
import { useFormat } from "@/lib/format";
import type { useBooking } from "@/lib/useBooking";

/** Daftar item space. Yang dibayar lewat sistem bisa dipilih jumlahnya; yang bayar di lokasi hanya ditampilkan. */
export function AddonMenu({ booking, hint }: { booking: Pick<ReturnType<typeof useBooking>, "menu" | "quantities" | "setQuantity">; hint?: string }) {
  const t = useTranslations("addons");
  const f = useFormat();
  const { menu, quantities, setQuantity } = booking;
  if (menu.length === 0) return null;
  const step = "btn-quiet size-11 shrink-0 p-0";
  return (
    <section aria-label={t("menuTitle")} className="grid gap-3 border-t border-zinc-900/10 pt-5 dark:border-white/10">
      <h2 className="text-lg font-semibold">{t("menuTitle")}</h2>
      <p className="text-sm text-zinc-600 dark:text-zinc-300">{hint ?? t("menuHint")}</p>
      <ul className="grid gap-3">
        {menu.map((a) => {
          const count = quantities[a.id] ?? 0;
          const max = 99;
          return (
            <li key={a.id} className="flex flex-wrap items-center gap-3">
              <AddonImage url={a.image_url} category={a.category} className="size-14" />
              <div className="min-w-40 flex-1">
                <p dir="auto" className="wrap-anywhere font-semibold">{a.name}</p>
                {a.description && <p dir="auto" className="wrap-anywhere text-sm text-zinc-600 dark:text-zinc-300">{a.description}</p>}
                <p className="text-sm">
                  <bdi>{f.money(a.price, a.currency)}</bdi> {t(`unit-${a.pricing_unit}`)}
                </p>
                {a.pay_at_venue && <p className="text-sm font-semibold">{t("venue")}</p>}
                {a.stock_qty != null && <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("available", { count: a.stock_qty })}</p>}
              </div>
              {!a.pay_at_venue && (
                <div className="flex items-center gap-2">
                  <button type="button" className={step} aria-label={t("less", { name: a.name })} disabled={count === 0} onClick={() => setQuantity(a.id, count - 1)}>
                    −
                  </button>
                  <span aria-live="polite" className="w-8 text-center font-semibold tabular-nums">{count}</span>
                  <button type="button" className={step} aria-label={t("more", { name: a.name })} disabled={count >= max} onClick={() => setQuantity(a.id, count + 1)}>
                    +
                  </button>
                </div>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
