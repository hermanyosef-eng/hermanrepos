"use client";

import { Plus, Trash2 } from "lucide-react";
import { useCallback, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { SYMBOL, type Currency } from "@/lib/money";
import type { CommissionTier } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useSubmit } from "@/lib/useSubmit";
import { useAdminToast } from "../AdminShell";

const PATH = "/admin/commission-tiers";
const MAX_TIERS = 10; // Sama dengan maxTiers di booking-service.

/** Tabel komisi platform. Satu formulir per mata uang yang dilayani. Co-admin hanya membacanya. */
export function CommissionTiers({ editable }: { editable: boolean }) {
  const t = useTranslations("tiers");
  const [tiers, setTiers] = useState<CommissionTier[] | null>(null);
  const load = useCallback(async () => setTiers(await api<CommissionTier[]>(PATH)), []);
  const { error } = useAdminActions(load);
  const currencies = [...new Set(tiers?.map((x) => x.currency))];
  return (
    <section className="grid grid-cols-1 gap-5">
      <div>
        <h2>{t("title")}</h2>
        <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("intro")}</p>
        {!editable && <p className="mt-2 font-semibold">{t("readOnly")}</p>}
      </div>
      <FormError error={error} />
      <div className="grid grid-cols-1 items-start gap-4 xl:grid-cols-2">
        {tiers && currencies.map((c) => <TierForm key={c} currency={c} editable={editable} saved={tiers.filter((x) => x.currency === c)} onSaved={setTiers} />)}
      </div>
    </section>
  );
}

interface Row {
  key: number;
  min: string;
  rate: string;
}

let nextKey = 0;
const toRow = (x: CommissionTier): Row => ({ key: nextKey++, min: String(x.min_monthly_revenue), rate: String(x.commission_rate) });

function TierForm({ currency, editable, saved, onSaved }: { currency: Currency; editable: boolean; saved: CommissionTier[]; onSaved: (all: CommissionTier[]) => void }) {
  const t = useTranslations("tiers");
  const common = useTranslations("common");
  const f = useFormat();
  const toast = useAdminToast();
  const [rows, setRows] = useState(() => saved.map(toRow));
  const { error, busy, run } = useSubmit(toast);

  const change = (key: number, field: "min" | "rate", value: string) => setRows((now) => now.map((r) => (r.key === key ? { ...r, [field]: value } : r)));
  function submit(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      const body = { currency, tiers: rows.map((r) => ({ min_monthly_revenue: Number(r.min), commission_rate: Number(r.rate) })) };
      onSaved(await api<CommissionTier[]>(PATH, { method: "PUT", body }));
      return t("saved");
    });
  }

  return (
    <form onSubmit={submit} aria-label={t("formLabel", { currency })} className="glass-panel grid grid-cols-1 gap-4 p-5 sm:p-6">
      <h3>{currency}</h3>
      <ol className="grid gap-4">
        {rows.map((r, i) => {
          const upper = rows[i + 1]?.min;
          return (
            <li key={r.key} className="grid grid-cols-[1fr_6.5rem_2.75rem] items-end gap-x-3 gap-y-1">
              <label className="field min-w-0">
                {t("from", { symbol: SYMBOL[currency] })}
                <input type="number" value={r.min} min={0} required readOnly={i === 0 || !editable} onChange={(e) => change(r.key, "min", e.target.value)} className="glass-input read-only:opacity-60" />
              </label>
              <label className="field">
                {t("rate")}
                <input type="number" value={r.rate} min={10} max={25} step={0.01} required readOnly={!editable} onChange={(e) => change(r.key, "rate", e.target.value)} className="glass-input read-only:opacity-60" />
              </label>
              {i > 0 && editable ? (
                <button
                  type="button"
                  className="btn-quiet mb-0.5 size-11 p-0 text-danger dark:text-danger-soft"
                  aria-label={t("remove", { number: i + 1 })}
                  onClick={() => setRows((now) => now.filter((x) => x.key !== r.key))}
                >
                  <Trash2 className="size-5" strokeWidth={1.75} aria-hidden />
                </button>
              ) : (
                <span />
              )}
              <p className="col-span-3 text-sm text-zinc-600 dark:text-zinc-300">
                {upper ? t("below", { amount: f.money(Number(upper), currency) }) : t("andAbove")}
              </p>
            </li>
          );
        })}
      </ol>
      <FormError error={error} />
      {editable && (
        <div className="flex flex-wrap justify-between gap-2">
          <button
            type="button"
            className="btn-quiet gap-2"
            disabled={rows.length >= MAX_TIERS}
            onClick={() => setRows((now) => [...now, { key: nextKey++, min: "", rate: now.at(-1)?.rate ?? "10" }])}
          >
            <Plus className="size-5" strokeWidth={1.75} aria-hidden />
            {t("add")}
          </button>
          <button className="btn" disabled={busy}>
            {common("save")}
          </button>
        </div>
      )}
    </form>
  );
}
