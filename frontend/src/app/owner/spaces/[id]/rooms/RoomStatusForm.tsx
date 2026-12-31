"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { Room, RoomStatus, Space } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

interface Booked {
  id: string;
  start_time: string;
  end_time: string;
}

const STATUSES: RoomStatus[] = ["AVAILABLE", "MAINTENANCE", "CLOSED"];

/** Menutup ruangan untuk perbaikan atau sementara. Booking yang sudah dibayar tidak dibatalkan otomatis, jadi ditampilkan. */
export function RoomStatusForm({ room, space, onSaved }: { room: Room; space: Space; onSaved: (message: string) => void }) {
  const t = useTranslations("roomStatus");
  const f = useFormat();
  const [status, setStatus] = useState<RoomStatus>(room.status ?? "AVAILABLE");
  const [booked, setBooked] = useState<Booked[] | null>(null);
  const { error, busy, run } = useSubmit(() => {});

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = Object.fromEntries(new FormData(e.currentTarget)) as Record<string, string>;
    const body = { status, status_note: data.status_note ?? "", closed_from: data.closed_from ?? "", closed_until: data.closed_until ?? "" };
    void run(async () => {
      await api(`/rooms/${room.id}`, { method: "PATCH", body });
      if (status !== "AVAILABLE") {
        const query = new URLSearchParams({ space_id: space.id, room_id: room.id, from: body.closed_from, until: body.closed_until });
        const list = await api<Booked[]>(`/owner/closure-bookings?${query}`);
        if (list.length > 0) {
          setBooked(list);
          return "";
        }
      }
      onSaved(t("saved", { name: room.name }));
      return "";
    });
  }

  if (booked)
    return (
      <div className="grid gap-3">
        <p className="font-semibold">{t("affected", { count: booked.length })}</p>
        <ul className="grid gap-1 text-sm">
          {booked.map((b) => (
            <li key={b.id}>{f.localTime(b.start_time, space.timezone)}</li>
          ))}
        </ul>
        <button type="button" className="btn justify-self-start" onClick={() => onSaved(t("saved", { name: room.name }))}>
          {t("done")}
        </button>
      </div>
    );
  return (
    <form onSubmit={submit} className="grid gap-4">
      <label className="field">
        {t("status")}
        <select value={status} onChange={(e) => setStatus(e.target.value as RoomStatus)} className="glass-input">
          {STATUSES.map((s) => (
            <option key={s} value={s}>
              {t(s)}
            </option>
          ))}
        </select>
      </label>
      {status !== "AVAILABLE" && (
        <>
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="field">
              {t("fromLabel")}
              <input type="date" name="closed_from" defaultValue={room.closed_from} className="glass-input" />
            </label>
            <label className="field">
              {t("untilLabel")}
              <input type="date" name="closed_until" defaultValue={room.closed_until} className="glass-input" />
            </label>
          </div>
          <label className="field">
            {t("note")}
            <input name="status_note" maxLength={300} defaultValue={room.status_note} className="glass-input" />
          </label>
          <p className="text-sm">{t("hint")}</p>
        </>
      )}
      <FormError error={error} />
      <button className="btn justify-self-start" disabled={busy}>
        {t("save")}
      </button>
    </form>
  );
}
