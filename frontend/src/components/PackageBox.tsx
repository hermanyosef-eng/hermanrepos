"use client";

import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { usePathname } from "next/navigation";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { newKey } from "@/lib/newKey";
import { usePayMethods } from "@/lib/usePayMethods";
import type { HourPackage, Purchase } from "@/lib/types";
import { useSession } from "@/lib/useSession";


/** Paket jam ruangan ini: memakai yang sudah dimiliki, atau membeli yang baru. */
export function PackageBox({ spaceId, roomId, hours, selected, onSelect }: { spaceId: string; roomId: string; hours: number; selected: string; onSelect: (id: string) => void }) {
  const t = useTranslations("packages");
  const f = useFormat();
  const session = useSession();
  const [offers, setOffers] = useState<HourPackage[]>([]);
  const [owned, setOwned] = useState<Purchase[]>([]);
  const [buying, setBuying] = useState<HourPackage | null>(null);
  const userId = session?.user.id;

  useEffect(() => {
    api<HourPackage[]>(`/packages/space/${spaceId}`)
      .then((list) => setOffers(Array.isArray(list) ? list : []))
      .catch(() => undefined); // Tanpa paket, booking tetap bisa jalan.
  }, [spaceId]);
  useEffect(() => {
    if (!userId) return;
    api<Purchase[]>("/packages/mine")
      .then((list) => setOwned(Array.isArray(list) ? list : []))
      .catch(() => undefined);
  }, [userId]);

  const mine = owned.filter((p) => p.room_id === roomId && p.status === "ACTIVE" && p.hours_total - p.hours_used >= hours);
  const sale = offers.filter((o) => o.room_id === roomId);
  if (mine.length === 0 && sale.length === 0) return null;
  return (
    <section aria-label={t("title")} className="grid gap-2">
      <h2 className="text-lg font-semibold">{t("title")}</h2>
      {mine.map((p) => (
        <label key={p.id} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
          <input type="checkbox" className="size-5" checked={selected === p.id} onChange={(e) => onSelect(e.target.checked ? p.id : "")} />
          <span className="min-w-0 wrap-anywhere">
            <span className="block font-semibold">{t("use", { name: p.name })}</span>
            <span className="block text-sm">{t("left", { count: p.hours_total - p.hours_used, date: f.mediumDate(p.expires_at!) })}</span>
          </span>
        </label>
      ))}
      {sale.map((o) => (
        <div key={o.id} className="flex flex-wrap items-center justify-between gap-2">
          <p className="min-w-0 wrap-anywhere">
            <span dir="auto" className="block font-semibold">{o.name}</span>
            <span className="block text-sm">{t("offer", { hours: o.hours, price: f.money(o.price, o.currency), days: o.valid_days })}</span>
            {(o.days.length < 7 || o.from_hour > 0 || o.to_hour < 24) && <span className="block text-sm">{t("limited", { from: o.from_hour, to: o.to_hour })}</span>}
          </p>
          <button type="button" className="btn-quiet min-h-11 px-5" aria-label={t("buyItem", { name: o.name })} onClick={() => setBuying(o)}>
            {t("buy")}
          </button>
        </div>
      ))}
      {buying && <BuyModal offer={buying} signedIn={!!userId} onClose={() => setBuying(null)} />}
    </section>
  );
}

function BuyModal({ offer, signedIn, onClose }: { offer: HourPackage; signedIn: boolean; onClose: () => void }) {
  const path = usePathname();
  const t = useTranslations("packages");
  const price = useTranslations("price");
  const f = useFormat();
  const [choice, setChoice] = useState("qris");
  const methods = usePayMethods();
  const method = methods.find((m) => m === choice) ?? methods[0] ?? "";
  const [quote, setQuote] = useState<Purchase | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const request = useRef({ method: "", id: "" });

  useEffect(() => {
    if (!signedIn) return;
    setQuote(null);
    api<Purchase>(`/packages/${offer.id}/quote?payment_method=${method}`)
      .then(setQuote)
      .catch((err: unknown) => setError(toApiError(err)));
  }, [offer.id, method, signedIn]);

  async function buy() {
    setBusy(true);
    setError(null);
    if (request.current.method !== method) request.current = { method, id: newKey() };
    try {
      const res = await api<Purchase>(`/packages/${offer.id}/buy`, { method: "POST", headers: { "Idempotency-Key": request.current.id }, body: { payment_method: method } });
      window.location.assign(res.payment_url || "/my-balance");
    } catch (err) {
      request.current = { method: "", id: "" };
      setError(toApiError(err));
      setBusy(false);
    }
  }

  return (
    <Modal title={t("buyItem", { name: offer.name })} onClose={onClose}>
      <p>{t("offer", { hours: offer.hours, price: f.money(offer.price, offer.currency), days: offer.valid_days })}</p>
      <p className="font-semibold">{t("noRefund")}</p>
      {!signedIn ? (
        <a href={`/auth?next=${encodeURIComponent(path)}`} className="btn justify-center">
          {t("signIn")}
        </a>
      ) : (
        <>
          <fieldset className="grid gap-2 empty:hidden" hidden={methods.length < 2}>
            <legend className="field-label mb-1.5">{price("method")}</legend>
            {methods.map((m) => (
              <label key={m} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
                <input type="radio" name="package-method" checked={method === m} onChange={() => setChoice(m)} />
                <span className="font-semibold">{price(`method-${m || "online"}`)}</span>
              </label>
            ))}
          </fieldset>
          {quote && (
            <p aria-live="polite" className="font-semibold">
              {t("total", { amount: f.money(quote.total, quote.currency), tax: f.money(quote.tax_amount, quote.currency), fee: f.money(quote.admin_fee_amount + quote.card_fee_amount, quote.currency) })}
            </p>
          )}
          <FormError error={error} />
          <button type="button" className="btn" disabled={!quote || busy} onClick={() => void buy()}>
            {t("pay")}
          </button>
        </>
      )}
    </Modal>
  );
}
