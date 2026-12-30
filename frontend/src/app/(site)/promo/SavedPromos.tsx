"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { PromoRow } from "@/components/PromoRow";
import { api } from "@/lib/api";
import type { Promo } from "@/lib/types";
import { useSession } from "@/lib/useSession";

/** Voucher simpanan customer. Tidak tampil untuk tamu. */
export function SavedPromos() {
  const t = useTranslations("promo");
  const customer = useSession()?.user.role === "customer";
  const [saved, setSaved] = useState<Promo[] | null>(null);
  useEffect(() => {
    if (!customer) return;
    api<Promo[]>("/vouchers/saved")
      .then(setSaved)
      .catch(() => setSaved(null));
  }, [customer]);
  if (!customer || !saved) return null;
  if (saved.length === 0)
    return (
      <section className="grid gap-2">
        <h2>{t("savedTitle")}</h2>
        <p className="text-zinc-600 dark:text-zinc-300">{t("noneSaved")}</p>
      </section>
    );
  return <PromoRow title={t("savedTitle")} promos={saved} />;
}
