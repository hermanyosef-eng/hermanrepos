"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { SlotOption } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { FormError } from "./FormError";

/** Antre untuk jam yang sudah terisi; diberi tahu kalau kosong lagi. */
export function WaitlistJoin({ spaceId, roomId, hours, timezone, taken }: { spaceId: string; roomId: string; hours: number; timezone: string; taken: SlotOption[] }) {
  const t = useTranslations("waitlist");
  const f = useFormat();
  const session = useSession();
  const [start, setStart] = useState("");
  const [joined, setJoined] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  if (session?.user.role !== "customer" || taken.length === 0) return null;
  const chosen = taken.some((s) => s.start_time === start) ? start : taken[0].start_time;

  async function join() {
    setError(null);
    setJoined(false);
    try {
      await api("/bookings/waitlist", { method: "POST", body: { space_id: spaceId, room_id: roomId, start_time: chosen, hours } });
      setJoined(true);
    } catch (err) {
      setError(toApiError(err));
    }
  }

  return (
    <div className="mt-3 grid gap-2">
      <p className="text-sm">{t("hint")}</p>
      <div className="flex flex-wrap items-end gap-2">
        <label className="field">
          {t("time")}
          <select
            className="glass-input"
            value={chosen}
            onChange={(e) => {
              setStart(e.target.value);
              setJoined(false);
            }}
          >
            {taken.map((s) => (
              <option key={s.start_time} value={s.start_time}>
                {f.clockIn(timezone, s.start_time)}
              </option>
            ))}
          </select>
        </label>
        <button type="button" className="btn-quiet min-h-11 px-5" onClick={() => void join()}>
          {t("join")}
        </button>
      </div>
      {joined && <p role="status">{t("joined")}</p>}
      <FormError error={error} />
    </div>
  );
}
