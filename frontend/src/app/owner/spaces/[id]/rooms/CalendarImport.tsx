"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Room, Space } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

interface Linked {
  room_id: string;
  host: string;
  last_synced_at: string | null;
  failed: boolean;
}

/** Menyambungkan alamat iCal per room, supaya jadwal sibuk di kalender owner menutup slot. */
export function CalendarImport({ space, rooms, onChanged }: { space: Space; rooms: Room[]; onChanged: () => void }) {
  const t = useTranslations("calendarImport");
  const f = useFormat();
  const [list, setList] = useState<Linked[]>([]);
  const load = useCallback(async () => {
    const data = await api<Linked[]>(`/owner/calendars?space_id=${space.id}`);
    setList(Array.isArray(data) ? data : []);
  }, [space.id]);
  const action = useSubmit(() => {
    void load();
    onChanged();
  });
  useEffect(() => void load().catch(() => setList([])), [load]);

  const save = (roomId: string, url: string, form?: HTMLFormElement) =>
    void action.run(async () => {
      await api("/owner/calendars", { method: "PUT", body: { space_id: space.id, room_id: roomId, url } });
      form?.reset();
      return "";
    });
  const add = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    save(String(data.get("room_id")), String(data.get("url")), e.currentTarget);
  };

  return (
    <section aria-label={t("title")} className="glass-panel grid gap-4 p-5">
      <div>
        <h2>{t("title")}</h2>
        <p className="text-zinc-600 dark:text-zinc-300">{t("note")}</p>
      </div>
      <form onSubmit={add} className="grid gap-3 sm:grid-cols-[1fr_2fr_auto] sm:items-end">
        <label className="field">
          {t("room")}
          <select name="room_id" className="glass-input">
            {rooms.map((r) => (
              <option key={r.id} value={r.id}>
                {r.name}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          {t("url")}
          <input type="url" name="url" required maxLength={1000} dir="ltr" autoComplete="off" className="glass-input min-w-0" />
        </label>
        <button type="submit" className="btn justify-self-start" disabled={action.busy || rooms.length === 0}>
          {t("save")}
        </button>
      </form>
      <FormError error={action.error} />
      <ul className="grid gap-2">
        {list.map((c) => (
          <li key={c.room_id} className="flex flex-wrap items-center justify-between gap-3 border-t border-zinc-200 pt-2 dark:border-zinc-700">
            <span className="min-w-0 wrap-anywhere">
              <bdi className="font-semibold">{rooms.find((r) => r.id === c.room_id)?.name}</bdi>
              {" · "}
              <bdi dir="ltr">{c.host}</bdi>
              <span className="block text-sm">{c.failed ? t("failed") : c.last_synced_at && t("synced", { time: f.shortTime(c.last_synced_at) })}</span>
            </span>
            <button type="button" className="btn-quiet min-h-11" disabled={action.busy} onClick={() => save(c.room_id, "")}>
              {t("remove")}
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}
