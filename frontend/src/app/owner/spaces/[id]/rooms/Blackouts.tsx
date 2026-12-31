"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { zoneLabel } from "@/lib/hours";
import type { Room, Space } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

interface Blackout {
  id: string;
  room_id: string;
  start_time: string;
  end_time: string;
  reason: string;
  source?: string;
}

/** Menutup jadwal room untuk perawatan atau sewa di luar aplikasi. */
export function Blackouts({ space, rooms }: { space: Space; rooms: Room[] }) {
  const t = useTranslations("blackouts");
  const f = useFormat();
  const [list, setList] = useState<Blackout[]>([]);
  const load = useCallback(async () => {
    setList((await api<Blackout[]>(`/owner/blackouts?space_id=${space.id}`)) ?? []);
  }, [space.id]);
  const action = useSubmit(() => void load());
  useEffect(() => void load().catch(() => setList([])), [load]);

  const add = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = e.currentTarget;
    const body = { ...Object.fromEntries(new FormData(form)), space_id: space.id };
    void action.run(async () => {
      await api("/owner/blackouts", { method: "POST", body });
      form.reset();
      return "";
    });
  };
  const remove = (id: string) =>
    void action.run(async () => {
      await api(`/owner/blackouts/${id}`, { method: "DELETE" });
      return "";
    });

  return (
    <section aria-label={t("title")} className="glass-panel grid gap-4 p-5">
      <div>
        <h2>{t("title")}</h2>
        <p className="text-zinc-600 dark:text-zinc-300">{t("note", { zone: zoneLabel(space.timezone) })}</p>
      </div>
      <form onSubmit={add} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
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
          {t("from")}
          <input type="datetime-local" name="from" required className="glass-input" />
        </label>
        <label className="field">
          {t("to")}
          <input type="datetime-local" name="to" required className="glass-input" />
        </label>
        <label className="field">
          {t("reason")}
          <input name="reason" maxLength={200} className="glass-input" />
        </label>
        <button type="submit" className="btn justify-self-start sm:col-span-2 lg:col-span-4" disabled={action.busy || rooms.length === 0}>
          {t("add")}
        </button>
      </form>
      <FormError error={action.error} />
      {list.length === 0 && <p>{t("empty")}</p>}
      <ul className="grid gap-2">
        {list.map((b) => (
          <li key={b.id} className="flex flex-wrap items-center justify-between gap-3 border-t border-zinc-200 pt-2 dark:border-zinc-700">
            <span>
              <bdi className="font-semibold">{rooms.find((r) => r.id === b.room_id)?.name}</bdi>
              {" · "}
              {f.localTime(b.start_time, space.timezone)} – {f.localTime(b.end_time, space.timezone)}
              {b.reason && <bdi className="block text-sm text-zinc-500 dark:text-zinc-400">{b.reason}</bdi>}
            </span>
            {!b.source && (
              <button type="button" className="btn-quiet min-h-11" disabled={action.busy} onClick={() => remove(b.id)}>
                {t("remove")}
              </button>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
