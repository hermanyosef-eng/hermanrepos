"use client";

import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { InactiveButton } from "@/components/InactiveButton";
import { PolicyNote } from "@/components/PolicyNote";
import { AddonMenu } from "@/components/AddonMenu";
import { PackageBox } from "@/components/PackageBox";
import { PriceSummary } from "@/components/PriceSummary";
import { RoomSelector } from "@/components/RoomSelector";
import { SlotPicker } from "@/components/SlotPicker";
import { useFormat } from "@/lib/format";
import { zoneLabel } from "@/lib/hours";
import type { Space } from "@/lib/types";
import { useBooking } from "@/lib/useBooking";

function Price({ amount, currency }: { amount: number; currency: Space["currency"] }) {
  const t = useTranslations("common");
  const f = useFormat();
  return (
    <p className="text-3xl font-semibold">
      {t.rich("perHourRich", { price: f.money(amount, currency), unit: (text) => <span className="text-lg text-zinc-500 dark:text-zinc-400">{text}</span> })}
    </p>
  );
}

/** Pengganti panel booking saat pemilik space nonaktif. */
export function BookingUnavailable({ space }: { space: Space }) {
  const t = useTranslations();
  return (
    <section aria-label={t("booking.label")} className="glass-panel grid gap-5 p-6 lg:sticky lg:top-24">
      <Price amount={space.price_per_hour} currency={space.currency} />
      <p>{t("booking.unavailable")}</p>
      <InactiveButton />
    </section>
  );
}

/** Panel booking: room, tanggal, durasi, slot, lalu lanjut ke pembayaran. */
export function BookingPicker({ space }: { space: Space }) {
  const t = useTranslations();
  const f = useFormat();
  const booking = useBooking(space, `/spaces/${space.slug}`);
  const { room, earliest, date, hours, slot, durations, refreshKey, error, blocked, pickRoom, pickDate, pickHours, pickSlot, book, canBook, action } = booking;

  return (
    <section aria-label={t("booking.label")} className="glass-panel grid gap-5 p-6 lg:sticky lg:top-24 lg:max-h-[calc(100dvh-7rem)] lg:overflow-y-auto">
      <Price amount={room.price_per_hour} currency={space.currency} />
      <RoomSelector space={space} value={room} onChange={pickRoom} />
      <div className="grid gap-5 sm:grid-cols-2 sm:gap-3">
        <label className="field">
          {t("booking.date")}
          <input
            type="date"
            value={date}
            min={earliest}
            onChange={(e) => e.target.value && pickDate(e.target.value)}
            className="glass-input"
          />
        </label>
        <label className="field">
          {t("booking.duration")}
          <select
            value={hours}
            onChange={(e) => pickHours(Number(e.target.value))}
            className="glass-input"
          >
            {durations.map((d) => (
              <option key={d} value={d}>
                {t("common.hours", { count: d })}
              </option>
            ))}
          </select>
        </label>
      </div>
      <SlotPicker spaceId={space.id} roomId={room.id} date={date} duration={hours} value={slot} onChange={pickSlot} refreshKey={refreshKey} />
      {slot && (
        <p className="text-lg font-semibold" aria-live="polite">
          {f.clockIn(space.timezone, slot.start_time)} – {f.clockIn(space.timezone, slot.end_time)} {zoneLabel(space.timezone)}
        </p>
      )}
      <PackageBox spaceId={booking.spaceId} roomId={booking.room.id} hours={booking.hours} selected={booking.packageId} onSelect={booking.pickPackage} />
      <AddonMenu booking={booking} />
      <PriceSummary booking={booking} currency={space.currency} />
      <PolicyNote policy={space} />
      {blocked && <p>{blocked}</p>}
      <FormError error={error} />
      <button type="button" className="btn" disabled={!canBook} onClick={book}>
        {action}
      </button>
    </section>
  );
}
