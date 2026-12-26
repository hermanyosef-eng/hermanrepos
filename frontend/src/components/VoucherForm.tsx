"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { Check } from "@/components/Check";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { useRegionConfig } from "@/components/RegionConfig";
import { api } from "@/lib/api";
import { fromInput, toInput } from "@/lib/inputTime";
import { SYMBOL, type Currency } from "@/lib/money";
import type { Space, Voucher } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

interface Props {
  path: string;
  /** Kosong berarti voucher baru. */
  voucher?: Voucher;
  /** Terisi untuk owner: space yang bisa dipilih. */
  spaces?: Space[];
  onClose: () => void;
  onSaved: () => void;
}

export function VoucherForm({ path, voucher, spaces, onClose, onSaved }: Props) {
  const t = useTranslations();
  const region = useRegionConfig();
  const { error, busy, run } = useSubmit(onSaved);
  const [spaceId, setSpaceId] = useState(voucher?.space_id ?? "");
  const [picked, setPicked] = useState<Currency>(voucher?.currency ?? spaces?.[0]?.currency ?? region.currency);
  // Voucher untuk satu space selalu memakai mata uang space itu.
  const fixed = spaces?.find((s) => s.id === spaceId)?.currency;
  const currency = fixed ?? picked;

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const text = (name: string) => String(form.get(name) ?? "").trim();
    const number = (name: string) => (text(name) ? Number(text(name)) : null);
    void run(async () => {
      await api(voucher ? `${path}/${voucher.id}` : path, {
        method: voucher ? "PATCH" : "POST",
        body: {
          code: text("code"),
          name: text("name"),
          discount_percent: number("discount_percent"),
          max_discount_amount: number("max_discount_amount"),
          min_transaction: number("min_transaction") ?? 0,
          usage_limit: number("usage_limit"),
          currency,
          space_id: spaceId || null,
          starts_at: fromInput(text("starts_at")),
          ends_at: fromInput(text("ends_at")),
          is_active: form.has("is_active"),
        },
      });
      return "";
    });
  }

  return (
    <Modal title={t(voucher ? "vouchers.editTitle" : "vouchers.add")} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
        <p className={`rounded-2xl p-4 sm:col-span-2 ${spaces ? "bg-amber-500/15 text-amber-900 dark:text-amber-200" : "bg-zinc-900/[0.05] dark:bg-white/10"}`}>
          {t(spaces ? "vouchers.ownerNote" : "vouchers.adminNote")}
        </p>
        <label className="field">
          {t("vouchers.code")}
          <input
            name="code"
            defaultValue={voucher?.code}
            required
            minLength={3}
            maxLength={32}
            pattern="[A-Za-z0-9_\-]+"
            title={t("vouchers.codeHint")}
            dir="ltr"
            autoComplete="off"
            spellCheck={false}
            className="glass-input uppercase"
          />
          <span className="field-hint">{t("vouchers.codeHint")}</span>
        </label>
        <label className="field">
          {t("vouchers.name")}
          <input name="name" defaultValue={voucher?.name} required maxLength={120} dir="auto" className="glass-input" />
          <span className="field-hint">{t("vouchers.nameHint")}</span>
        </label>
        <label className="field">
          {t("vouchers.percent")}
          <input name="discount_percent" type="number" defaultValue={voucher?.discount_percent} required min={0.01} max={100} step={0.01} className="glass-input" />
        </label>
        {spaces && (
          <label className="field">
            {t("vouchers.space")}
            <select value={spaceId} onChange={(e) => setSpaceId(e.target.value)} className="glass-input">
              <option value="">{t("vouchers.allSpaces")}</option>
              {spaces.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.title}
                </option>
              ))}
            </select>
          </label>
        )}
        {region.countries.length > 1 && (
          <label className="field">
            {t("vouchers.currency")}
            <select value={currency} disabled={!!fixed} onChange={(e) => setPicked(e.target.value as Currency)} className="glass-input">
              {region.countries.map((c) => (
                <option key={c.code}>{c.currency}</option>
              ))}
            </select>
          </label>
        )}
        <label className="field">
          {t("vouchers.max", { symbol: SYMBOL[currency] })}
          <input name="max_discount_amount" type="number" defaultValue={voucher?.max_discount_amount ?? ""} min={1} className="glass-input" />
          <span className="field-hint">{t("vouchers.noLimit")}</span>
        </label>
        <label className="field">
          {t("vouchers.min", { symbol: SYMBOL[currency] })}
          <input name="min_transaction" type="number" defaultValue={voucher?.min_transaction || ""} min={0} className="glass-input" />
          <span className="field-hint">{t("vouchers.noLimit")}</span>
        </label>
        <label className="field">
          {t("vouchers.quota")}
          <input name="usage_limit" type="number" defaultValue={voucher?.usage_limit ?? ""} min={1} max={2_000_000_000} className="glass-input" />
          <span className="field-hint">{t("vouchers.noLimit")}</span>
        </label>
        <label className="field sm:col-start-1">
          {t("vouchers.startsAt")}
          <input name="starts_at" type="datetime-local" defaultValue={toInput(voucher?.starts_at)} className="glass-input" />
        </label>
        <label className="field">
          {t("vouchers.endsAt")}
          <input name="ends_at" type="datetime-local" defaultValue={toInput(voucher?.ends_at)} className="glass-input" />
        </label>
        <p className="text-sm text-zinc-600 sm:col-span-2 dark:text-zinc-300">{t("vouchers.timeHint")}</p>
        <Check name="is_active" label={t("vouchers.activate")} on={voucher?.is_active ?? true} />
        <div className="grid gap-4 sm:col-span-2">
          <FormError error={error} />
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" className="btn-quiet px-6 py-3" onClick={onClose}>
              {t("common.cancel")}
            </button>
            <button className="btn" disabled={busy}>
              {t("common.save")}
            </button>
          </div>
        </div>
      </form>
    </Modal>
  );
}
