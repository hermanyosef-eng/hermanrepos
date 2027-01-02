"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { usePayMethods } from "@/lib/usePayMethods";
import type { Booking, Charge, MyBooking, Purchase } from "@/lib/types";

/** Tambah jam di belakang booking, dengan jam paket atau harga normal. */
export function ExtendModal({ booking: b, onClose, onDone }: { booking: MyBooking; onClose: () => void; onDone: (message: string) => void }) {
  const t = useTranslations("packages");
  const price = useTranslations("price");
  const common = useTranslations("common");
  const orders = useTranslations("orders");
  const f = useFormat();
  const card = b.payment_method === "card";
  const [hours, setHours] = useState(1);
  const [choice, setChoice] = useState("qris");
  const methods = usePayMethods().filter((m) => m !== "card");
  const [quote, setQuote] = useState<{ key: string; charge: Charge } | null>(null);
  const [owned, setOwned] = useState<Purchase[]>([]);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api<Purchase[]>("/packages/mine")
      .then((list) => setOwned((Array.isArray(list) ? list : []).filter((p) => p.room_id === b.room_id && p.status === "ACTIVE")))
      .catch(() => undefined);
  }, [b.room_id]);
  const usable = owned.filter((p) => p.hours_total - p.hours_used >= hours);
  const fromPackage = usable.some((p) => p.id === choice);
  // Kosong berarti gateway yang memilih; booking kartu hanya boleh ditambah dengan kartu.
  const method = card ? "card" : methods.find((m) => m === choice) ?? methods[0] ?? "";
  const key = `${hours}|${method}`;
  const ready = quote?.key === key ? quote.charge : null;

  useEffect(() => {
    if (fromPackage) return;
    const abort = new AbortController();
    setError(null);
    api<Charge>(`/bookings/${b.id}/extend/calculate`, { method: "POST", body: { hours, payment_method: method }, signal: abort.signal })
      .then((charge) => setQuote({ key, charge }))
      .catch((err: unknown) => {
        if (!abort.signal.aborted) setError(toApiError(err));
      });
    return () => abort.abort();
  }, [key, hours, method, fromPackage, b.id]);

  async function submit() {
    setBusy(true);
    setError(null);
    try {
      const res = await api<{ booking: Booking; charge?: { status: string; payment_url?: string } }>(`/bookings/${b.id}/extend`, {
        method: "POST",
        body: fromPackage ? { hours, package_id: choice } : { hours, payment_method: method },
      });
      if (res.charge?.status === "PENDING" && res.charge.payment_url) return window.location.assign(res.charge.payment_url);
      // Jam bisa terisi di antara tagihan dan pembayaran; uangnya dikembalikan dan jamnya tidak bertambah.
      if (res.charge && res.charge.status !== "PAID") {
        setError(toApiError(new Error(orders(`status-${res.charge.status as Charge["status"]}`))));
        setBusy(false);
        return;
      }
      onDone(t("extended"));
    } catch (err) {
      setError(toApiError(err));
      setBusy(false);
    }
  }

  const picked = fromPackage ? choice : method;
  const option = (value: string, label: string) => (
    <label key={value} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
      <input type="radio" name="extend-pay" checked={picked === value} onChange={() => setChoice(value)} />
      <span className="font-semibold wrap-anywhere">{label}</span>
    </label>
  );

  return (
    <Modal title={`${t("extend")}: ${b.space_title}`} onClose={onClose}>
      <p className="text-sm">{t("extendHint", { time: f.localTime(b.end_time, b.timezone) })}</p>
      <label className="field">
        {t("hours")}
        <select className="glass-input" value={hours} onChange={(e) => setHours(Number(e.target.value))}>
          {[1, 2, 3, 4].map((n) => (
            <option key={n} value={n}>
              {common("hours", { count: n })}
            </option>
          ))}
        </select>
      </label>
      <fieldset className="grid gap-2 empty:hidden">
        <legend className="field-label mb-1.5">{price("method")}</legend>
        {usable.map((p) => option(p.id, t("use", { name: p.name })))}
        {card ? option("card", price("method-card")) : methods.map((m) => option(m, price(`method-${m || "online"}`)))}
      </fieldset>
      {!fromPackage && ready && (
        <p aria-live="polite" className="font-semibold">
          {orders("total", { amount: f.money(ready.total, ready.currency), tax: f.money(ready.tax_amount, ready.currency) })}
        </p>
      )}
      <FormError error={error} />
      <button type="button" className="btn" disabled={busy || (!fromPackage && !ready)} onClick={() => void submit()}>
        {t("extendSubmit")}
      </button>
    </Modal>
  );
}
