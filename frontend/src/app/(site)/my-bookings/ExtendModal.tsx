"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Booking, MyBooking, Purchase } from "@/lib/types";

const METHODS = ["qris", "va", "balance"] as const;

/** Tambah jam di belakang booking, dengan jam paket atau harga normal. */
export function ExtendModal({ booking: b, onClose, onDone }: { booking: MyBooking; onClose: () => void; onDone: (message: string) => void }) {
  const t = useTranslations("packages");
  const price = useTranslations("price");
  const common = useTranslations("common");
  const f = useFormat();
  const card = b.payment_method === "card";
  const [hours, setHours] = useState(1);
  const [pay, setPay] = useState<string>(card ? "card" : "qris");
  const [owned, setOwned] = useState<Purchase[]>([]);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api<Purchase[]>("/packages/mine")
      .then((list) => setOwned((Array.isArray(list) ? list : []).filter((p) => p.room_id === b.room_id && p.status === "ACTIVE")))
      .catch(() => undefined);
  }, [b.room_id]);
  const usable = owned.filter((p) => p.hours_total - p.hours_used >= hours);

  async function submit() {
    setBusy(true);
    setError(null);
    const fromPackage = usable.some((p) => p.id === pay);
    try {
      const res = await api<{ booking: Booking; charge?: { status: string; payment_url?: string } }>(`/bookings/${b.id}/extend`, {
        method: "POST",
        body: fromPackage ? { hours, package_id: pay } : { hours, payment_method: pay },
      });
      if (res.charge?.status === "PENDING" && res.charge.payment_url) return window.location.assign(res.charge.payment_url);
      onDone(t("extended"));
    } catch (err) {
      setError(toApiError(err));
      setBusy(false);
    }
  }

  const option = (value: string, label: string) => (
    <label key={value} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
      <input type="radio" name="extend-pay" checked={pay === value} onChange={() => setPay(value)} />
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
      <fieldset className="grid gap-2">
        <legend className="field-label mb-1.5">{price("method")}</legend>
        {usable.map((p) => option(p.id, t("use", { name: p.name })))}
        {card ? option("card", price("method-card")) : METHODS.map((m) => option(m, price(`method-${m}`)))}
      </fieldset>
      <FormError error={error} />
      <button type="button" className="btn" disabled={busy} onClick={() => void submit()}>
        {t("extendSubmit")}
      </button>
    </Modal>
  );
}
