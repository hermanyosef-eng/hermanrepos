"use client";

import { useId } from "react";
import { useTranslations } from "next-intl";
import { categoryIcon } from "@/lib/categories";
import { useFormat } from "@/lib/format";
import { closureOf } from "@/lib/closure";
import { RoomStatusNotice } from "./RoomStatusNotice";
import type { Room, Space } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";

interface Props {
  space: Space;
  value: Room;
  onChange: (room: Room) => void;
  className?: string;
}

/** Pilihan room di space ini. Tidak tampil kalau room-nya hanya satu. */
export function RoomSelector({ space, value, onChange, className = "" }: Props) {
  const t = useTranslations();
  const f = useFormat();
  const categoryName = useCategoryName();
  const name = useId();
  if (space.rooms.length < 2) return null;
  return (
    <fieldset className="min-w-0">
      <legend className="field-label mb-2">{t("rooms.choose")}</legend>
      <div className={`grid gap-2 ${className}`}>
        {space.rooms.map((r) => {
          const Icon = categoryIcon(r.category_icon);
          return (
            <label
              key={r.id}
              className="glass-pill flex cursor-pointer items-center gap-3 rounded-[24px] px-4 py-3 transition-all duration-300 hover:bg-white/90 active:scale-[0.98] has-checked:border-transparent has-checked:bg-brand has-checked:text-on-brand has-focus-visible:outline-3 has-focus-visible:outline-brand dark:not-has-checked:hover:bg-white/15"
            >
              <input type="radio" name={name} value={r.id} checked={r.id === value.id} onChange={() => onChange(r)} className="sr-only" />
              <Icon className="size-5 shrink-0" strokeWidth={1.75} aria-hidden />
              <span className="min-w-0 flex-1">
                <span dir="auto" className="block font-semibold wrap-anywhere">
                  {r.name}
                </span>
                <span className="block text-sm">
                  {categoryName(r.category, r.category_name)}
                </span>
                {closureOf(r, space.timezone) && <span className="badge-warning mt-1">{t(`roomStatus.${closureOf(r, space.timezone)!.status}`)}</span>}
                <span className="flex flex-wrap gap-x-3 text-sm">
                  <span>{t("common.people", { count: r.capacity })}</span>
                  {r.area_sqm !== null && <bdi className="whitespace-nowrap">{f.number(r.area_sqm)} m²</bdi>}
                </span>
              </span>
              <span className="shrink-0 text-sm font-semibold tabular-nums">{t("common.perHour", { price: f.money(r.price_per_hour, space.currency) })}</span>
            </label>
          );
        })}
      </div>
      <div className="mt-3 empty:hidden">
        <RoomStatusNotice room={value} timeZone={space.timezone} />
      </div>
      {value.description && (
        <p dir="auto" className="mt-3 text-sm">
          {value.description}
        </p>
      )}
    </fieldset>
  );
}
