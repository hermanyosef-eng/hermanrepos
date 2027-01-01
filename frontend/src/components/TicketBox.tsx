"use client";

import { useRef, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import { dayLabel } from "@/lib/eventDates";
import { useFormat } from "@/lib/format";
import type { Currency } from "@/lib/money";
import { newKey } from "@/lib/newKey";
import type { TicketOrder, TicketType } from "@/lib/types";
import { useSession } from "@/lib/useSession";

const METHODS = ["qris", "va", "balance"] as const;

/** Daftar jenis tiket sebuah event beserta pembeliannya. */
export function TicketBox({ tickets, currency }: { tickets: TicketType[]; currency: Currency }) {
  const t = useTranslations("admissions");
  const f = useFormat();
  const locale = useLocale();
  const [buying, setBuying] = useState<TicketType | null>(null);
  return (
    <section aria-label={t("title")} className="grid gap-3">
      <h2 className="text-lg font-semibold">{t("title")}</h2>
      {tickets.map((ticket) => {
        const left = ticket.quota - ticket.sold;
        const price = ticket.price > 0 ? f.money(ticket.price, currency) : t("free");
        return (
          <div key={ticket.id} className="flex flex-wrap items-center justify-between gap-2">
            <p className="min-w-0 wrap-anywhere">
              <span dir="auto" className="block font-semibold">
                {ticket.name}
              </span>
              <span className="block text-sm">
                {price} · {ticket.day ? dayLabel(ticket.day, locale) : t("allDays")}
              </span>
              <span className="block text-sm">{!ticket.open ? t("closed") : left > 0 ? t("left", { count: left }) : t("soldOut")}</span>
            </p>
            {ticket.open && left > 0 && (
              <button type="button" className="btn-quiet min-h-11 px-5" aria-label={t("getItem", { name: ticket.name })} onClick={() => setBuying(ticket)}>
                {t(ticket.price > 0 ? "buy" : "rsvp")}
              </button>
            )}
          </div>
        );
      })}
      {buying && <BuyModal ticket={buying} currency={currency} onClose={() => setBuying(null)} />}
    </section>
  );
}

function BuyModal({ ticket, currency, onClose }: { ticket: TicketType; currency: Currency; onClose: () => void }) {
  const t = useTranslations("admissions");
  const price = useTranslations("price");
  const f = useFormat();
  const session = useSession();
  const [quantity, setQuantity] = useState(1);
  const [method, setMethod] = useState<(typeof METHODS)[number]>("qris");
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const request = useRef({ form: "", id: "" });
  const max = Math.min(5, ticket.quota - ticket.sold);

  async function buy() {
    setBusy(true);
    setError(null);
    const form = `${method}:${quantity}`;
    if (request.current.form !== form) request.current = { form, id: newKey() };
    try {
      const res = await api<TicketOrder>(`/admissions/${ticket.id}/buy`, {
        method: "POST",
        headers: { "Idempotency-Key": request.current.id },
        body: { quantity, payment_method: ticket.price > 0 ? method : "" },
      });
      window.location.assign(res.payment_url || "/my-bookings");
    } catch (err) {
      request.current = { form: "", id: "" };
      setError(toApiError(err));
      setBusy(false);
    }
  }

  return (
    <Modal title={t("getItem", { name: ticket.name })} onClose={onClose}>
      <p className="font-semibold">{t("noRefund")}</p>
      {!session ? (
        <a href="/auth" className="btn justify-center">
          {t("signIn")}
        </a>
      ) : (
        <>
          <label className="field">
            {t("quantity")}
            <select value={quantity} onChange={(e) => setQuantity(Number(e.target.value))} className="glass-input">
              {Array.from({ length: max }, (_, i) => (
                <option key={i + 1} value={i + 1}>
                  {i + 1}
                </option>
              ))}
            </select>
          </label>
          {ticket.price > 0 && (
            <>
              <fieldset className="grid gap-2">
                <legend className="field-label mb-1.5">{price("method")}</legend>
                {METHODS.map((m) => (
                  <label key={m} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
                    <input type="radio" name="ticket-method" checked={method === m} onChange={() => setMethod(m)} />
                    <span className="font-semibold">{price(`method-${m}`)}</span>
                  </label>
                ))}
              </fieldset>
              <p aria-live="polite" className="font-semibold">
                {t("total", { amount: f.money(ticket.price * quantity, currency) })}
              </p>
            </>
          )}
          <FormError error={error} />
          <button type="button" className="btn" disabled={busy} onClick={() => void buy()}>
            {t(ticket.price > 0 ? "pay" : "rsvp")}
          </button>
        </>
      )}
    </Modal>
  );
}
