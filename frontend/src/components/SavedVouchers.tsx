"use client";

import { TicketPercent } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Promo } from "@/lib/types";
import { useSession } from "@/lib/useSession";

/** Voucher simpanan yang bisa dipakai di space ini; satu ketukan memasangnya. */
export function SavedVouchers({ spaceId, onPick }: { spaceId: string; onPick: (code: string) => void }) {
  const t = useTranslations("price");
  const freeItem = useTranslations("addons");
  const f = useFormat();
  const customer = useSession()?.user.role === "customer";
  const [list, setList] = useState<Promo[] | null>(null);
  useEffect(() => {
    if (!customer) return;
    api<Promo[]>(`/vouchers/saved?space_id=${spaceId}`)
      .then(setList)
      .catch(() => setList(null));
  }, [customer, spaceId]);
  if (!customer || !list) return null;
  return (
    <div className="grid gap-2">
      <p className="field-label">{t("savedVouchers")}</p>
      {list.length === 0 ? (
        <p className="text-sm text-zinc-600 dark:text-zinc-300">
          {t("noSaved")}{" "}
          <Link href="/promo" className="font-semibold text-brand underline">
            {t("seePromos")}
          </Link>
        </p>
      ) : (
        <ul className="flex flex-wrap gap-2">
          {list.map((p) => (
            <li key={p.code}>
              <button type="button" className="btn-quiet min-h-11 gap-2 px-4" onClick={() => onPick(p.code)}>
                <TicketPercent className="size-5" strokeWidth={1.5} aria-hidden />
                <bdi>{p.code}</bdi>
                <span className="text-sm">{p.discount_percent > 0 ? f.percent(p.discount_percent) : freeItem("freeItem", { name: p.free_addon_name ?? "" })}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
