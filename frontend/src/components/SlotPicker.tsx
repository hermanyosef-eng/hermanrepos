"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { isAllDay, zoneLabel } from "@/lib/hours";
import type { Availability, SlotOption } from "@/lib/types";
import { FormError } from "./FormError";

interface Props {
  spaceId: string;
  roomId: string;
  /** YYYY-MM-DD di zona waktu space; kosong berarti belum siap. */
  date: string;
  duration: number;
  value: SlotOption | null;
  onChange: (slot: SlotOption | null) => void;
  /** Ubah nilainya untuk memuat ulang, misalnya setelah slot keburu diambil orang lain. */
  refreshKey?: number;
  /** Booking yang sedang dipindah jadwalnya; jam yang ia tempati dianggap kosong. */
  exceptBooking?: string;
  /** Jumlah kolom; bawaannya untuk panel samping yang sempit. */
  columns?: string;
}

/** Pilihan jam mulai dari backend. Slot yang tidak tersedia tampil tapi tidak bisa dipilih. */
export function SlotPicker({ spaceId, roomId, date, duration, value, onChange, refreshKey = 0, exceptBooking, columns = "grid-cols-4 sm:grid-cols-6 lg:grid-cols-4" }: Props) {
  const t = useTranslations();
  const f = useFormat();
  const [data, setData] = useState<Availability | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  useEffect(() => {
    if (!date) return;
    const ctrl = new AbortController();
    setData(null);
    setError(null);
    api<Availability>(`/spaces/${spaceId}/availability?room_id=${roomId}&date=${date}&duration=${duration}${exceptBooking ? `&except_booking=${exceptBooking}` : ""}`, { signal: ctrl.signal })
      .then(setData)
      .catch((err: unknown) => {
        if (!ctrl.signal.aborted) setError(toApiError(err));
      });
    return () => ctrl.abort();
  }, [spaceId, roomId, date, duration, refreshKey, exceptBooking]);

  if (error) return <FormError error={error} />;
  if (!data) {
    return (
      <p role="status" className="min-h-44">
        {t("booking.loading")}
      </p>
    );
  }
  if (data.is_closed) return <p role="status">{t("booking.closedDay")}</p>;

  const zone = zoneLabel(data.timezone);
  const openLabel = isAllDay(data)
    ? `${t("space.open24")} ${zone}`
    : t("booking.openHours", { hours: f.range({ open_time: data.open_time ?? "", close_time: data.close_time ?? "" }), zone });
  const noneLeft = data.slots.every((s) => !s.available);
  return (
    <fieldset>
      <legend className="field-label">{t("booking.start")}</legend>
      <p className="badge-success mt-2 mb-3">{openLabel}</p>
      <div className={`grid gap-2 ${columns}`}>
        {data.slots.map((s) => {
          const label = f.clockIn(data.timezone, s.start_time);
          const inRange = !!value && s.start_time >= value.start_time && new Date(s.start_time) < new Date(value.end_time);
          const status = s.reason && t(`booking.reason${s.reason}`);
          return (
            <button
              key={s.start_time}
              type="button"
              disabled={!s.available && !inRange}
              aria-pressed={value?.start_time === s.start_time}
              aria-label={status ? t("booking.slotStatus", { time: label, status }) : t("booking.slot", { time: label })}
              title={status}
              onClick={() => s.available && onChange(s)}
              className={`h-11 rounded-2xl font-semibold tabular-nums transition-all duration-300 enabled:active:scale-[0.97] disabled:cursor-not-allowed disabled:line-through disabled:opacity-40 ${
                inRange
                  ? "bg-brand text-on-brand"
                  : "enabled:bg-emerald-500/10 enabled:text-emerald-800 enabled:hover:bg-emerald-500/20 dark:enabled:text-emerald-300"
              }`}
            >
              {label}
            </button>
          );
        })}
      </div>
      {noneLeft && (
        <p role="status" className="mt-3">
          {t("booking.noneLeft", { count: duration })}
        </p>
      )}
    </fieldset>
  );
}
