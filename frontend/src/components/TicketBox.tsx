"use client";

import { useRef, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { usePathname } from "next/navigation";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import { dayLabel } from "@/lib/eventDates";
import { useFormat } from "@/lib/format";
import { usePayMethods } from "@/lib/usePayMethods";
import type { Currency } from "@/lib/money";
import { newKey } from "@/lib/newKey";
import type { EventSession, TicketOrder, TicketType } from "@/lib/types";
import { useSession } from "@/lib/useSession";


/** Daftar jenis tiket sebuah event beserta pembeliannya. */
export function TicketBox({ tickets, sessions = [], currency }: { tickets: TicketType[]; sessions?: EventSession[]; currency: Currency }) {
  const t = useTranslations("admissions");
  const f = useFormat();
  const locale = useLocale();
  const [buying, setBuying] = useState<TicketType | null>(null);
  // Sesi yang bisa dipakai satu jenis tiket: harinya cocok, belum selesai, dan masih ada kursi.
  const usable = (ticket: TicketType) => sessions.filter((s) => s.open && s.sold < s.capacity && (!ticket.day || ticket.day === s.day));
  return (
    <section aria-label={t("title")} className="grid gap-3">
      <h2 className="text-lg font-semibold">{t("title")}</h2>
      {sessions.length > 0 && (
        <ul aria-label={t("sessions")} className="grid gap-1 text-sm">
          {sessions.map((s) => (
            <li key={s.id} className="flex flex-wrap justify-between gap-x-3">
              <span className="min-w-0 wrap-anywhere">
                <bdi className="font-semibold">{s.name}</bdi> · {dayLabel(s.day, locale)}, <span dir="ltr">{s.start}–{s.end}</span>
              </span>
              <span>{!s.open ? t("closed") : s.sold < s.capacity ? t("seats", { count: s.capacity - s.sold }) : t("full")}</span>
            </li>
          ))}
        </ul>
      )}
      {tickets.map((ticket) => {
        const left = sessions.length > 0 && usable(ticket).length === 0 ? 0 : ticket.quota - ticket.sold;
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
      {buying && <BuyModal ticket={buying} sessions={usable(buying)} currency={currency} onClose={() => setBuying(null)} />}
    </section>
  );
}

function BuyModal({ ticket, sessions, currency, onClose }: { ticket: TicketType; sessions: EventSession[]; currency: Currency; onClose: () => void }) {
  const path = usePathname();
  const t = useTranslations("admissions");
  const price = useTranslations("price");
  const f = useFormat();
  const session = useSession();
  const [quantity, setQuantity] = useState(1);
  const [choice, setChoice] = useState("qris");
  const methods = usePayMethods().filter((m) => m !== "card");
  const method = methods.find((m) => m === choice) ?? methods[0] ?? "";
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const request = useRef({ form: "", id: "" });
  const locale = useLocale();
  const [sessionId, setSessionId] = useState(sessions[0]?.id ?? "");
  const chosen = sessions.find((s) => s.id === sessionId);
  const max = Math.min(5, ticket.quota - ticket.sold, chosen ? chosen.capacity - chosen.sold : 5);

  async function buy() {
    setBusy(true);
    setError(null);
    const form = `${method}:${quantity}:${sessionId}`;
    if (request.current.form !== form) request.current = { form, id: newKey() };
    try {
      const res = await api<TicketOrder>(`/admissions/${ticket.id}/buy`, {
        method: "POST",
        headers: { "Idempotency-Key": request.current.id },
        body: { quantity, payment_method: ticket.price > 0 ? method : "", ...(sessionId && { session_id: sessionId }) },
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
        <a href={`/auth?next=${encodeURIComponent(path)}`} className="btn justify-center">
          {t("signIn")}
        </a>
      ) : (
        <>
          {sessions.length > 0 && (
            <label className="field">
              {t("session")}
              <select
                value={sessionId}
                onChange={(e) => {
                  setSessionId(e.target.value);
                  setQuantity(1);
                }}
                className="glass-input min-w-0"
              >
                {sessions.map((s) => (
                  <option key={s.id} value={s.id}>
                    {`${s.name} · ${dayLabel(s.day, locale)}, ${s.start}–${s.end} (${t("seats", { count: s.capacity - s.sold })})`}
                  </option>
                ))}
              </select>
            </label>
          )}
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
              <fieldset className="grid gap-2 empty:hidden" hidden={methods.length < 2}>
                <legend className="field-label mb-1.5">{price("method")}</legend>
                {methods.map((m) => (
                  <label key={m} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
                    <input type="radio" name="ticket-method" checked={method === m} onChange={() => setChoice(m)} />
                    <span className="font-semibold">{price(`method-${m || "online"}`)}</span>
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
