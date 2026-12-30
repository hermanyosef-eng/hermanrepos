"use client";

import { Plus, Trash2 } from "lucide-react";
import { useRef, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { Room, Voucher, VoucherWindow } from "@/lib/types";

const MAX_WINDOWS = 14; // Sama dengan MaxWindows di booking-service.
const WEEKDAYS = "1,2,3,4,5";
const WEEKEND = "0,6";

/** Isian syarat pemakaian di formulir voucher. rooms kosong berarti room tidak bisa dipilih; children tampil di sebelah minimal jam. */
export function VoucherRuleFields({ voucher, rooms, children }: { voucher?: Voucher; rooms: Pick<Room, "id" | "name">[]; children?: ReactNode }) {
  const t = useTranslations("vouchers");
  const f = useFormat();
  const next = useRef(voucher?.windows.length ?? 0);
  const [rows, setRows] = useState<(VoucherWindow & { key: number })[]>(() => voucher?.windows.map((w, key) => ({ ...w, key })) ?? []);

  // Pilihan hari: setiap hari, hari kerja, akhir pekan, atau satu hari (mulai Senin).
  const choices: [string, string][] = [
    ["", t("everyDay")],
    [WEEKDAYS, t("weekdays")],
    [WEEKEND, t("weekend")],
    ...[1, 2, 3, 4, 5, 6, 0].map((d): [string, string] => [String(d), f.dayName(d)]),
  ];

  return (
    <fieldset className="grid content-start gap-4 border-t border-zinc-900/10 pt-4 lg:gap-3 lg:border-t-0 lg:border-s lg:ps-6 lg:pt-0 dark:border-white/10">
      <legend className="pe-2 font-semibold">{t("rulesTitle")}</legend>
      <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("rulesHint")}</p>
      <div className="grid gap-2 empty:hidden lg:max-h-[max(9.25rem,18dvh)] lg:overflow-y-auto">
      {rows.map((row, i) => {
        const value = row.days.join(",");
        return (
          <div key={row.key} role="group" aria-label={t("window", { number: i + 1 })} className="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] items-end gap-2 rounded-2xl bg-zinc-900/[0.05] p-3 lg:p-2 dark:bg-white/10">
            <label className="field col-span-3">
              {t("day")}
              <select name="window_days" defaultValue={value} className="glass-input">
                {!choices.some(([v]) => v === value) && <option value={value}>{row.days.map((d) => f.dayName(d)).join(", ")}</option>}
                {choices.map(([v, label]) => (
                  <option key={v} value={v}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
            <label className="field">
              {t("hourFrom")}
              <input name="window_from" type="time" required defaultValue={row.from} className="glass-input" />
            </label>
            <label className="field">
              {t("hourTo")}
              <input name="window_to" type="time" required defaultValue={row.to} className="glass-input" />
            </label>
            <button type="button" aria-label={t("removeWindow", { number: i + 1 })} className="grid size-11 place-items-center rounded-full hover:bg-rose-500/15" onClick={() => setRows(rows.filter((r) => r.key !== row.key))}>
              <Trash2 className="size-5" strokeWidth={1.5} aria-hidden />
            </button>
          </div>
        );
      })}
      </div>
      {rows.length < MAX_WINDOWS && (
        <button type="button" className="btn-quiet min-h-11 w-fit gap-2 px-4" onClick={() => setRows([...rows, { key: next.current++, days: [], from: "09:00", to: "17:00" }])}>
          <Plus className="size-5" strokeWidth={1.5} aria-hidden />
          {t("addWindow")}
        </button>
      )}
      <div className="grid content-start gap-4 sm:grid-cols-2 lg:grid-cols-1 lg:gap-3 xl:grid-cols-2">
      <label className="field">
        {t("minHours")}
        <input name="min_hours" type="number" min={0} max={72} defaultValue={voucher?.min_hours || ""} placeholder={t("unlimited")} className="glass-input" />
      </label>
      {children}
      </div>
      {rooms.length > 0 && (
        // key: ganti space berarti daftar room-nya lain; isian lain tetap.
        <div key={rooms[0].id} role="group" aria-label={t("rooms")} className="grid content-start gap-2">
          <p className="field-label">{t("rooms")}</p>
          <div className="flex flex-wrap gap-2">
            {rooms.map((r) => (
              <label key={r.id} className="glass-input flex min-h-11 w-fit cursor-pointer items-center gap-2 lg:min-h-9 lg:py-1 has-checked:ring-2 has-checked:ring-brand">
                <input type="checkbox" name="room_ids" value={r.id} defaultChecked={!!voucher?.room_ids.includes(r.id)} className="size-5 accent-brand" />
                {r.name}
              </label>
            ))}
          </div>
        </div>
      )}
    </fieldset>
  );
}
