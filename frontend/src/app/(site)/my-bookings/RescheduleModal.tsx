"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { SlotPicker } from "@/components/SlotPicker";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { dateIn } from "@/lib/hours";
import type { Booking, Charge, MyBooking, SlotOption } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

/** Memilih jadwal lain untuk booking yang sudah dibayar. Room dan durasinya tetap; jam yang lebih mahal membayar selisih. */
export function RescheduleModal({ booking: b, onClose, onDone }: { booking: MyBooking; onClose: () => void; onDone: (message: string) => void }) {
  const t = useTranslations();
  const f = useFormat();
  const earliest = dateIn(b.timezone, 1);
  const [date, setDate] = useState(() => new Date(b.start_time).toLocaleDateString("en-CA", { timeZone: b.timezone }));
  const [slot, setSlot] = useState<SlotOption | null>(null);
  const [attempt, setAttempt] = useState(0);
  const { error, busy, run } = useSubmit(onDone);

  const [quote, setQuote] = useState<{ start: string; charge: Charge } | null>(null);
  const start = slot && slot.start_time !== b.start_time ? slot.start_time : "";
  const extra = quote && quote.start === start ? quote.charge : null;

  useEffect(() => {
    if (!start) return;
    const abort = new AbortController();
    api<Charge>(`/bookings/${b.id}/reschedule/calculate`, { method: "POST", body: { start_time: start }, signal: abort.signal })
      .then((charge) => setQuote({ start, charge }))
      .catch(() => undefined); // Penolakannya ditampilkan saat dikirim.
    return () => abort.abort();
  }, [start, b.id]);

  const submit = () =>
    void run(async () => {
      if (!slot) return "";
      try {
        const res = await api<Booking>(`/bookings/${b.id}/reschedule`, { method: "POST", body: { start_time: slot.start_time } });
        if (res?.charge?.payment_url) {
          window.location.assign(res.charge.payment_url);
          return t("reschedule.payFirst");
        }
      } catch (err) {
        // Slotnya mungkin baru diambil orang lain, jadi pilihan jam dimuat ulang.
        setSlot(null);
        setAttempt((n) => n + 1);
        throw err;
      }
      return t("reschedule.done", { space: b.space_title, time: f.localTime(slot.start_time, b.timezone) });
    });

  return (
    <Modal title={t("reschedule.title", { space: b.space_title })} onClose={onClose}>
      <p>{t("reschedule.current", { time: f.localTime(b.start_time, b.timezone) })}</p>
      <p>{t("reschedule.note", { count: b.duration_hours })}</p>
      <p>{t("reschedule.once")}</p>
      <label className="field justify-self-start">
        {t("booking.date")}
        <input
          type="date"
          value={date}
          min={earliest}
          onChange={(e) => {
            if (!e.target.value) return;
            setDate(e.target.value);
            setSlot(null);
          }}
          className="glass-input"
        />
      </label>
      <SlotPicker
        spaceId={b.space_id}
        roomId={b.room_id}
        date={date}
        duration={b.duration_hours}
        value={slot}
        onChange={setSlot}
        refreshKey={attempt}
        exceptBooking={b.id}
        columns="grid-cols-4 sm:grid-cols-6"
      />
      <FormError error={error} />
      <div className="flex flex-wrap items-center gap-3">
        <button type="button" className="btn" disabled={!slot || slot.start_time === b.start_time || busy} onClick={submit}>
          {t("reschedule.submit")}
        </button>
        <button type="button" className="btn-quiet px-6" onClick={onClose}>
          {t("common.back")}
        </button>
        {slot && (
          <p aria-live="polite" className="w-full font-semibold">
            {f.localTime(slot.start_time, b.timezone)}
            {extra && <span className="block">{extra.total > 0 ? t("reschedule.extra", { amount: f.money(extra.total, extra.currency) }) : t("reschedule.noExtra")}</span>}
          </p>
        )}
      </div>
    </Modal>
  );
}
