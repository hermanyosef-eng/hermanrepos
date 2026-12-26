"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { useFormat } from "@/lib/format";
import { hoursOn, zoneLabel } from "@/lib/hours";
import type { Space } from "@/lib/types";
import type { useBooking } from "@/lib/useBooking";

const minutes = (clock: string) => {
  const [h, m] = clock.split(/[:.]/).map(Number);
  return h * 60 + m;
};

/** Kartu sesi ala Live Activity: ringkas saat kosong, melebar saat jam dipilih. */
export function SessionCard({ space, booking }: { space: Space; booking: ReturnType<typeof useBooking> }) {
  const t = useTranslations("booking");
  const f = useFormat();
  const { room, date, hours, slot, error, blocked, price, canBook, action, book } = booking;
  // Isi terakhir tetap tampil selama kartu menutup.
  const [shown, setShown] = useState({ slot, date, hours });
  useEffect(() => {
    if (slot) setShown({ slot, date, hours });
  }, [slot, date, hours]);

  const view = slot ? { slot, date, hours } : shown;
  const open = view.slot ? hoursOn(space.operating_hours, view.date) : undefined;
  let bar = { left: 0, width: 0 };
  if (view.slot && open) {
    const from = minutes(open.open_time);
    const day = minutes(open.close_time) - from;
    const left = ((minutes(f.clockIn(space.timezone, view.slot.start_time)) - from) / day) * 100;
    // Sesi yang lewat tengah malam berhenti di ujung bar.
    bar = { left, width: Math.min((view.hours * 6000) / day, 100 - left) };
  }

  return (
    <section
      aria-label={t("summary")}
      className="sticky bottom-3 z-40 rounded-[28px] border border-white/10 bg-ink p-5 text-white shadow-[0_16px_48px_rgba(0,0,0,0.28)] lg:top-24 lg:bottom-auto lg:col-start-2 lg:row-start-2 lg:self-start"
    >
      <div
        inert={!slot}
        className={`grid transition-all duration-500 ease-[cubic-bezier(0.32,0.72,0,1)] ${slot ? "grid-rows-[1fr] opacity-100" : "grid-rows-[0fr] opacity-0"}`}
      >
        <div className="overflow-hidden" aria-live="polite">
          {view.slot && (
            <div className="pb-5">
              {space.rooms.length > 1 && (
                <p dir="auto" className="font-semibold wrap-anywhere">
                  {room.name}
                </p>
              )}
              <p className="text-zinc-400">{f.longDate(view.date)}</p>
              <p className="mt-1 text-3xl font-semibold tracking-[-0.02em]">
                {f.clockIn(space.timezone, view.slot.start_time)} – {f.clockIn(space.timezone, view.slot.end_time)}{" "}
                <span className="text-base font-medium tracking-normal text-zinc-400">{zoneLabel(space.timezone)}</span>
              </p>
              {open && (
                <div aria-hidden className="mt-4 [@media(max-height:700px)]:hidden">
                  <div className="relative h-2.5 overflow-hidden rounded-full bg-white/15">
                    <div
                      className="absolute inset-y-0 rounded-full bg-violet-400 dark:bg-brand transition-all duration-500 ease-[cubic-bezier(0.32,0.72,0,1)]"
                      style={{ insetInlineStart: `${bar.left}%`, width: `${bar.width}%` }}
                    />
                  </div>
                  <div className="mt-1.5 flex justify-between text-sm text-zinc-400">
                    <span>{t("opensAt", { time: f.clockText(open.open_time) })}</span>
                    <span>{t("closesAt", { time: f.clockText(open.close_time) })}</span>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </div>
      {(error || blocked) && (
        // Kartu ini gelap di kedua mode, jadi pesan error memakai versi gelapnya.
        <div className="dark mb-4">
          <FormError error={error} />
          {blocked && <p>{blocked}</p>}
        </div>
      )}
      <div className="flex flex-wrap items-center gap-3">
        <p className="leading-tight">
          <span className="block text-xl font-semibold">{f.money(!slot ? room.price_per_hour : price ? price.total_paid_amount : hours * room.price_per_hour, space.currency)}</span>
          <span className="text-sm text-zinc-400">{!slot ? t("perHour") : price ? t("totalFor", { count: hours }) : t("forHours", { count: hours })}</span>
        </p>
        <button
          type="button"
          disabled={!canBook}
          onClick={book}
          className="btn flex-1 px-4 whitespace-nowrap disabled:bg-white/10 disabled:text-white/75 disabled:opacity-100 dark:disabled:bg-white/10 dark:disabled:text-white/75 dark:disabled:opacity-100"
        >
          {action}
        </button>
      </div>
    </section>
  );
}
