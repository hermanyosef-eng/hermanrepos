"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { AddonMenu } from "@/components/AddonMenu";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { newKey } from "@/lib/newKey";
import { usePayMethods } from "@/lib/usePayMethods";
import type { Charge, MyBooking, SpaceAddon } from "@/lib/types";

/** Pesan item tambahan untuk booking yang sudah lunas, sampai 30 menit sebelum sesi berakhir. */
export function OrderModal({ booking: b, onClose, onPaid }: { booking: MyBooking; onClose: () => void; onPaid: () => void }) {
  const t = useTranslations("orders");
  const price = useTranslations("price");
  const f = useFormat();
  const money = (n: number) => f.money(n, b.currency);
  const card = b.payment_method === "card";
  const [menu, setMenu] = useState<SpaceAddon[] | null>(null);
  const [quantities, setQuantities] = useState<Record<string, number>>({});
  const [choice, setChoice] = useState("qris");
  const methods = usePayMethods().filter((m) => m !== "card");
  const method = card ? "card" : methods.find((m) => m === choice) ?? methods[0] ?? "";
  const [quote, setQuote] = useState<{ key: string; charge: Charge } | null>(null);
  const [orders, setOrders] = useState<Charge[]>([]);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const addons = JSON.stringify(Object.entries(quantities).filter(([, n]) => n > 0).map(([addon_id, quantity]) => ({ addon_id, quantity })));
  const key = `${method}|${addons}`;
  const request = useRef({ selection: "", id: "" });

  const loadOrders = useCallback(async () => {
    const list = await api<Charge[]>(`/bookings/${b.id}/orders`);
    setOrders(Array.isArray(list) ? list : []);
  }, [b.id]);
  useEffect(() => {
    api<SpaceAddon[]>(`/spaces/${b.space_id}/addons`)
      .then((list) => setMenu((Array.isArray(list) ? list : []).filter((a) => !a.pay_at_venue)))
      .catch((err: unknown) => setError(toApiError(err)));
    loadOrders().catch(() => undefined);
  }, [b.space_id, loadOrders]);

  useEffect(() => {
    if (addons === "[]") return;
    const abort = new AbortController();
    api<Charge>(`/bookings/${b.id}/orders/calculate`, { method: "POST", body: { addons: JSON.parse(addons) as unknown, payment_method: method }, signal: abort.signal })
      .then((charge) => setQuote({ key, charge }))
      .catch((err: unknown) => {
        if (!abort.signal.aborted) setError(toApiError(err));
      });
    return () => abort.abort();
  }, [key, addons, method, b.id]);

  const ready = addons !== "[]" && quote?.key === key ? quote.charge : null;

  async function order() {
    if (!ready) return;
    setBusy(true);
    setError(null);
    if (request.current.selection !== key) request.current = { selection: key, id: newKey() };
    try {
      const charge = await api<Charge>(`/bookings/${b.id}/orders`, {
        method: "POST",
        headers: { "Idempotency-Key": request.current.id },
        body: { addons: JSON.parse(addons) as unknown, payment_method: method },
      });
      if (charge.status === "PENDING" && charge.payment_url) return window.location.assign(charge.payment_url);
      request.current = { selection: "", id: "" };
      setQuantities({});
      await loadOrders();
      onPaid();
    } catch (err) {
      setError(toApiError(err));
      request.current = { selection: "", id: "" };
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal title={`${t("title")}: ${b.space_title}`} onClose={onClose}>
      <div className="grid gap-4">
        {menu === null && !error && <p role="status">{t("loading")}</p>}
        {menu?.length === 0 && <p>{t("nothing")}</p>}
        <AddonMenu
          hint={t("hint")}
          booking={{
            menu: menu ?? [],
            quantities,
            setQuantity: (id, count) => {
              setError(null);
              setQuantities((q) => ({ ...q, [id]: count }));
            },
          }}
        />
        {!!menu?.length && !card && methods.length > 1 && (
          <fieldset className="grid gap-2">
            <legend className="field-label mb-1.5">{price("method")}</legend>
            {methods.map((m) => (
              <label key={m} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
                <input type="radio" name="order-method" value={m} checked={method === m} onChange={() => setChoice(m)} />
                <span className="font-semibold">{price(`method-${m || "online"}`)}</span>
              </label>
            ))}
          </fieldset>
        )}
        {ready && (
          <p aria-live="polite" className="font-semibold">
            {t("total", { amount: money(ready.total), tax: money(ready.tax_amount) })}
          </p>
        )}
        <FormError error={error} />
        {!!menu?.length && (
          <button type="button" className="btn" disabled={!ready || busy} onClick={() => void order()}>
            {t("pay")}
          </button>
        )}
        {orders.length > 0 && (
          <ul aria-label={t("history")} className="grid gap-2 border-t border-zinc-900/10 pt-3 dark:border-white/10">
            {orders.map((o) => (
              <li key={o.id} className="flex flex-wrap items-center justify-between gap-2 text-sm">
                <span dir="auto" className="wrap-anywhere">
                  {o.kind === "EXTEND" ? t("extraHours") : o.kind === "RESCHEDULE" ? t("difference") : o.lines.map((l) => `${l.name} × ${l.quantity}`).join(", ")} · <bdi>{money(o.total)}</bdi>
                </span>
                <span className="font-semibold">{o.status === "PAID" && o.served_at ? t("served") : t(`status-${o.status}`)}</span>
                {o.status === "PENDING" && o.payment_url && (
                  <a href={o.payment_url} className="btn-quiet min-h-11">
                    {t("continue")}
                  </a>
                )}
              </li>
            ))}
          </ul>
        )}
      </div>
    </Modal>
  );
}
