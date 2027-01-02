"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, toApiError, type ApiError } from "@/lib/api";
import { dayLabel } from "@/lib/eventDates";
import { EXPERIENCE_MODES, type Experience, type ExperienceBooking, type ExperienceMode, type ExperiencePrice, type ExperienceSlot } from "@/lib/experience";
import { useFormat } from "@/lib/format";
import { zoneLabel } from "@/lib/hours";
import { newKey } from "@/lib/newKey";
import { useSession } from "@/lib/useSession";

const pad = (n: number) => String(n).padStart(2, "0");
const monthKey = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}`;

/** Kartu booking: mode, kalender, jam, jumlah tamu, rincian harga dari server, lalu bayar. */
export function BookingCard({ experience: x }: { experience: Experience }) {
  const t = useTranslations("experience");
  const pay = useTranslations("price");
  const locale = useLocale();
  const f = useFormat();
  const session = useSession();
  const offered = EXPERIENCE_MODES.filter((m) => (m === "OPEN" ? x.open_price_per_person : x.private_price_per_group) !== null);
  const [mode, setMode] = useState<ExperienceMode>(offered[0] ?? "OPEN");
  const [month, setMonth] = useState(() => new Date(new Date().getFullYear(), new Date().getMonth(), 1));
  const [slots, setSlots] = useState<ExperienceSlot[] | null>(null);
  const [day, setDay] = useState("");
  const [slotId, setSlotId] = useState("");
  const [guests, setGuests] = useState(1);
  const [price, setPrice] = useState<ExperiencePrice | null>(null);
  const [methods, setMethods] = useState<string[]>([]);
  const [method, setMethod] = useState("");
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  // Bulan kosong dilewati otomatis paling banyak tiga kali, hanya sebelum pengunjung memilih sendiri.
  const skips = useRef(3);
  const request = useRef({ form: "", id: "" });
  const [reload, setReload] = useState(0);

  useEffect(() => {
    let stale = false;
    setSlots(null);
    api<ExperienceSlot[]>(`/experiences/${x.slug}/slots?month=${monthKey(month)}`)
      .then((list) => {
        if (stale) return;
        if (list.length === 0 && skips.current > 0) {
          skips.current -= 1;
          setMonth(new Date(month.getFullYear(), month.getMonth() + 1, 1));
          return;
        }
        skips.current = 0;
        setSlots(list);
      })
      .catch((err: unknown) => !stale && setError(toApiError(err)));
    return () => {
      stale = true;
    };
  }, [x.slug, month, reload]);

  const inMode = (slots ?? []).filter((s) => s.booking_mode === mode);
  const days = new Set(inMode.map((s) => s.slot_date));
  const times = inMode.filter((s) => s.slot_date === day);
  const slot = times.find((s) => s.id === slotId);
  const max = slot ? (mode === "OPEN" ? slot.capacity - slot.booked_count : slot.capacity) : 1;
  const count = Math.min(guests, max);

  useEffect(() => {
    let stale = false;
    setPrice(null);
    if (!slot) return;
    api<{ price: ExperiencePrice; payment_methods: string[] }>(`/experience-slots/${slot.id}/quote?guests=${count}`)
      .then((q) => {
        if (stale) return;
        setPrice(q.price);
        setMethods(q.payment_methods);
        setMethod((m) => (q.payment_methods.includes(m) ? m : (q.payment_methods[0] ?? "")));
      })
      .catch((err: unknown) => !stale && setError(toApiError(err)));
    return () => {
      stale = true;
    };
  }, [slot?.id, count]);

  function move(step: number) {
    skips.current = 0;
    setDay("");
    setSlotId("");
    setMonth(new Date(month.getFullYear(), month.getMonth() + step, 1));
  }

  async function book() {
    if (!slot) return;
    setBusy(true);
    setError(null);
    const form = `${slot.id}:${count}:${method}`;
    if (request.current.form !== form) request.current = { form, id: newKey() };
    try {
      const res = await api<ExperienceBooking>("/experiences/bookings", {
        method: "POST",
        headers: { "Idempotency-Key": request.current.id },
        body: { slot_id: slot.id, guests_count: count, payment_method: method },
      });
      window.location.assign(res.payment_url || "/my-bookings");
    } catch (err) {
      request.current = { form: "", id: "" };
      setError(toApiError(err));
      setSlotId("");
      setReload((n) => n + 1);
      setBusy(false);
    }
  }

  const first = (month.getDay() + 6) % 7; // Minggu dimulai hari Senin.
  const length = new Date(month.getFullYear(), month.getMonth() + 1, 0).getDate();
  const weekday = new Intl.DateTimeFormat(locale, { weekday: "narrow" });

  return (
    <section aria-label={t("book")} className="glass-panel grid gap-4 p-5">
      <div role="group" aria-label={t("mode")} className="grid grid-cols-2 gap-1 rounded-full bg-zinc-100 p-1 dark:bg-white/10">
        {offered.map((m) => (
          <button
            key={m}
            type="button"
            aria-pressed={m === mode}
            onClick={() => {
              setMode(m);
              setDay("");
              setSlotId("");
              setGuests(1);
            }}
            className="min-h-11 rounded-full px-3 text-sm font-semibold aria-pressed:bg-brand aria-pressed:text-on-brand only:col-span-2"
          >
            {t(`mode-${m}`)}
          </button>
        ))}
      </div>
      <p className="text-sm">{t(`modeHint-${mode}`)}</p>

      <div className="grid gap-2">
        <div className="flex items-center justify-between">
          <button type="button" aria-label={t("prevMonth")} className="btn-quiet size-11 !p-0" disabled={monthKey(month) <= monthKey(new Date())} onClick={() => move(-1)}>
            <ChevronLeft className="size-5 rtl:rotate-180" strokeWidth={1.5} aria-hidden />
          </button>
          <p aria-live="polite" className="font-semibold">
            {new Intl.DateTimeFormat(locale, { month: "long", year: "numeric" }).format(month)}
          </p>
          <button type="button" aria-label={t("nextMonth")} className="btn-quiet size-11 !p-0" onClick={() => move(1)}>
            <ChevronRight className="size-5 rtl:rotate-180" strokeWidth={1.5} aria-hidden />
          </button>
        </div>
        <div className="grid grid-cols-7 gap-1 text-center text-sm">
          {/* 1 Januari 2024 adalah Senin. */}
          {Array.from({ length: 7 }, (_, i) => (
            <span key={i} aria-hidden className="text-zinc-500">
              {weekday.format(new Date(2024, 0, 1 + i))}
            </span>
          ))}
          {Array.from({ length: first }, (_, i) => (
            <span key={`kosong-${i}`} />
          ))}
          {Array.from({ length }, (_, i) => {
            const date = `${monthKey(month)}-${pad(i + 1)}`;
            const open = days.has(date);
            return (
              <button
                key={date}
                type="button"
                disabled={!open}
                aria-pressed={date === day}
                aria-label={dayLabel(date, locale)}
                onClick={() => {
                  setDay(date);
                  setSlotId("");
                }}
                className="aspect-square rounded-xl font-semibold disabled:font-normal disabled:text-zinc-400 enabled:bg-zinc-100 aria-pressed:!bg-brand aria-pressed:text-on-brand dark:disabled:text-zinc-600 dark:enabled:bg-white/10"
              >
                {i + 1}
              </button>
            );
          })}
        </div>
        {slots === null && !error && <p role="status">{t("loading")}</p>}
        {slots === null && error && (
          <button type="button" className="btn-quiet min-h-11" onClick={() => (setError(null), setReload((n) => n + 1))}>
            {t("retry")}
          </button>
        )}
        {slots !== null && inMode.length === 0 && <p role="status" className="text-sm">{t("noSlots")}</p>}
      </div>

      {times.length > 0 && (
        <fieldset className="grid gap-2">
          <legend className="field-label mb-1.5">{t("time", { zone: zoneLabel(x.timezone) })}</legend>
          {times.map((s) => (
            <label key={s.id} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
              <input type="radio" name="slot" checked={s.id === slotId} onChange={() => setSlotId(s.id)} />
              <span className="font-semibold">
                {s.start_time}–{s.end_time}
              </span>
              {s.booking_mode === "OPEN" && <span className="ms-auto text-sm">{t("seats", { count: s.capacity - s.booked_count })}</span>}
            </label>
          ))}
        </fieldset>
      )}

      {slot && (
        <label className="field">
          {t("guests")}
          <select value={count} onChange={(e) => setGuests(Number(e.target.value))} className="glass-input">
            {Array.from({ length: max }, (_, i) => (
              <option key={i + 1} value={i + 1}>
                {i + 1}
              </option>
            ))}
          </select>
        </label>
      )}

      {price && (
        <dl aria-live="polite" className="grid grid-cols-[1fr_auto] gap-x-3 gap-y-1 text-sm">
          <dt>{t("basePrice")}</dt>
          <dd className="text-end">{f.money(price.base_amount, price.currency)}</dd>
          <dt>{x.fee_label || t("platformFee")}</dt>
          <dd className="text-end">{f.money(price.platform_fee, price.currency)}</dd>
          {price.tax_amount > 0 && (
            <>
              <dt>{t("tax")}</dt>
              <dd className="text-end">{f.money(price.tax_amount, price.currency)}</dd>
            </>
          )}
          <dt className="border-t border-zinc-200 pt-2 text-base font-semibold dark:border-white/10">{t("total")}</dt>
          <dd className="border-t border-zinc-200 pt-2 text-end text-base font-semibold dark:border-white/10">{f.money(price.total_amount, price.currency)}</dd>
        </dl>
      )}

      {price && session && methods.length > 1 && (
        <fieldset className="grid gap-2">
          <legend className="field-label mb-1.5">{pay("method")}</legend>
          {(["qris", "va", "balance"] as const).map(
            (m) =>
              methods.includes(m) && (
                <label key={m} className="glass-input flex cursor-pointer items-center gap-3 has-checked:ring-2 has-checked:ring-brand">
                  <input type="radio" name="experience-method" checked={method === m} onChange={() => setMethod(m)} />
                  <span className="font-semibold">{pay(`method-${m}`)}</span>
                </label>
              ),
          )}
        </fieldset>
      )}
      <FormError error={error} />
      {session ? (
        <button type="button" className="btn min-h-12" disabled={!price || busy} onClick={() => void book()}>
          {t("bookAction")}
        </button>
      ) : (
        <Link href={`/auth?next=${encodeURIComponent(`/experiences/${x.slug}`)}`} prefetch={false} className="btn min-h-12 justify-center">
          {t("signIn")}
        </Link>
      )}
      <p className="text-xs text-zinc-500 dark:text-zinc-400">{t("noRefund")}</p>
    </section>
  );
}
