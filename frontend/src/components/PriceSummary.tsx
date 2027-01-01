"use client";

import { X } from "lucide-react";
import { Fragment, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { useErrorText } from "@/lib/errorText";
import { useFormat } from "@/lib/format";
import type { Currency } from "@/lib/money";
import type { useBooking } from "@/lib/useBooking";
import { SavedVouchers } from "./SavedVouchers";

/** Rincian harga dan kode voucher. Muncul setelah jam dipilih, karena harganya baru bisa dihitung saat itu. */
export function PriceSummary({ booking, currency }: { booking: ReturnType<typeof useBooking>; currency: Currency }) {
  const t = useTranslations("price");
  const f = useFormat();
  const text = useErrorText();
  const [code, setCode] = useState("");
  const { price, pricing, voucherError, applyVoucher } = booking;
  if (!price) return null;

  function submit(e: FormEvent) {
    e.preventDefault();
    if (code.trim()) applyVoucher(code);
  }

  const row = (label: string, amount: number, minus = false) => (
    <div className="flex justify-between gap-4">
      <dt className="text-zinc-600 dark:text-zinc-300">{label}</dt>
      <dd className="tabular-nums" dir="ltr">
        {minus && "−"}
        {f.money(amount, currency)}
      </dd>
    </div>
  );
  return (
    <section aria-label={t("title")} className="grid gap-4 border-t border-zinc-900/10 pt-5 dark:border-white/10">
      {price.last_minute && <p className="badge-success">{t("lastMinuteNote")}</p>}
      {booking.packageId ? null : price.voucher_code ? (
        <p className="flex items-center justify-between gap-3 rounded-2xl bg-emerald-500/15 py-1 ps-4 pe-1 font-semibold text-emerald-800 dark:text-emerald-300">
          <span className="wrap-anywhere">{t("applied", { code: price.voucher_code })}</span>
          <button
            type="button"
            aria-label={t("remove", { code: price.voucher_code })}
            className="flex size-11 shrink-0 items-center justify-center rounded-full transition-all duration-300 hover:bg-emerald-500/15 active:scale-[0.98]"
            onClick={() => {
              setCode("");
              applyVoucher("");
            }}
          >
            <X className="size-5" strokeWidth={1.75} aria-hidden />
          </button>
        </p>
      ) : (
        <div className="grid gap-4">
        <SavedVouchers spaceId={booking.spaceId} onPick={applyVoucher} />
        <form onSubmit={submit} className="grid gap-1.5">
          <label htmlFor="voucher" className="field-label">
            {t("voucher")}
          </label>
          <div className="flex gap-2">
            <input
              id="voucher"
              value={code}
              onChange={(e) => setCode(e.target.value)}
              maxLength={32}
              dir="ltr"
              autoComplete="off"
              autoCapitalize="characters"
              spellCheck={false}
              aria-invalid={!!voucherError}
              className="glass-input min-w-0 flex-1 uppercase"
            />
            <button className="btn-quiet shrink-0 px-5" disabled={!code.trim() || pricing}>
              {t("apply")}
            </button>
          </div>
          {voucherError && (
            <p role="alert" className="text-sm font-semibold text-rose-700 dark:text-rose-300">
              {text.message(voucherError)}
            </p>
          )}
        </form>
        </div>
      )}
      {!!price.methods?.length && (
        <fieldset className="grid gap-2">
          <legend className="field-label mb-1.5">{t("method")}</legend>
          {price.methods.map((m) => (
            <label key={m} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
              <input type="radio" name="payment-method" value={m} checked={(booking.method || price.methods?.[0]) === m} onChange={() => booking.pickMethod(m)} />
              <span className="font-semibold">{t(`method-${m}`)}</span>
              {m === "card" && <span className="ms-auto text-sm text-zinc-600 dark:text-zinc-300">{t("cardNote")}</span>}
            </label>
          ))}
        </fieldset>
      )}
      <dl aria-live="polite" aria-busy={pricing} className={`grid gap-2 transition-opacity duration-300 ${pricing ? "opacity-50" : ""}`}>
        {row(t("subtotal"), price.subtotal_amount)}
        {price.addons?.map((a) => (
          <Fragment key={a.addon_id}>{row(`${a.name} × ${a.quantity}`, a.amount)}</Fragment>
        ))}
        {price.discount_amount > 0 && row(t(price.last_minute ? "lastMinute" : "discount"), price.discount_amount, true)}
        {row(t("adminFee"), price.admin_fee_amount)}
        {!!price.card_fee_amount && row(t("cardFee"), price.card_fee_amount)}
        {price.tax_amount > 0 && row(t(`tax-${currency}`, { rate: f.percent(price.tax_rate) }), price.tax_amount)}
        <div className="flex justify-between gap-4 border-t border-zinc-900/10 pt-3 text-lg font-semibold dark:border-white/10">
          <dt>{t("total")}</dt>
          <dd className="tabular-nums" dir="ltr">
            {f.money(price.total_paid_amount, currency)}
          </dd>
        </div>
      </dl>
    </section>
  );
}
