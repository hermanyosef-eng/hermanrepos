"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { api, toApiError, type ApiError } from "./api";
import { dateIn, hoursOn } from "./hours";
import type { Room, SlotOption, Space } from "./types";
import { useSession } from "./useSession";

const MAX_DURATION = 72; // Sama dengan MaxDurationHours di booking-service.

/** State dan aksi booking satu space: room, tanggal, durasi, slot, lalu lanjut ke pembayaran. */
export function useBooking(space: Space, returnTo: string) {
  const t = useTranslations("booking");
  const router = useRouter();
  const session = useSession();
  // Diisi setelah mount supaya hasil render server dan browser tidak berbeda.
  const [today, setToday] = useState("");
  const [date, setDate] = useState("");
  const asked = useSearchParams().get("room");
  const [room, setRoom] = useState(space.rooms.find((r) => r.id === asked) ?? space.rooms[0]);
  const [hours, setHours] = useState(room.min_duration_hours);
  const [slot, setSlot] = useState<SlotOption | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);
  const [error, setError] = useState<ApiError | null>(null);
  const [sending, setSending] = useState(false);

  useEffect(() => {
    setToday(dateIn(space.timezone));
    // Mulai dari besok, lompati hari tutup.
    const week = Array.from({ length: 7 }, (_, i) => dateIn(space.timezone, i + 1));
    setDate(week.find((d) => hoursOn(space.operating_hours, d)) ?? week[0]);
  }, [space.timezone, space.operating_hours]);

  const durations = Array.from({ length: 6 }, (_, i) => room.min_duration_hours + i * room.duration_step_hours).filter(
    (d) => d <= MAX_DURATION,
  );

  function change(update: () => void) {
    update();
    setSlot(null); // Slot lama belum tentu tersedia untuk pilihan baru.
    setError(null);
  }

  async function book() {
    if (!slot) return;
    if (!session) {
      // Room yang dipilih tetap terpilih setelah masuk.
      const back = space.rooms.length > 1 ? `${returnTo}?room=${room.id}` : returnTo;
      router.push(`/auth?next=${encodeURIComponent(back)}`);
      return;
    }
    setSending(true);
    setError(null);
    try {
      const res = await api<{ payment_url: string }>("/bookings", {
        method: "POST",
        body: { space_id: space.id, room_id: room.id, start_time: slot.start_time, end_time: slot.end_time },
      });
      window.location.assign(res.payment_url);
    } catch (err) {
      const apiErr = toApiError(err);
      setSending(false);
      setError(apiErr);
      if (apiErr.status === 409 || apiErr.status === 422) {
        setSlot(null);
        setRefreshKey((k) => k + 1);
      }
    }
  }

  const blocked =
    session && session.user.role !== "customer" ? t("wrongRole") : session?.user.id === space.provider_id ? t("ownSpace") : null;
  return {
    room,
    today,
    date,
    hours,
    slot,
    durations,
    refreshKey,
    error,
    /** Alasan akun ini tidak bisa booking di sini. */
    blocked,
    pickRoom: (next: Room) =>
      change(() => {
        setRoom(next);
        setHours(next.min_duration_hours);
      }),
    pickDate: (next: string) => change(() => setDate(next)),
    pickHours: (next: number) => change(() => setHours(next)),
    pickSlot: setSlot,
    book,
    canBook: !!slot && !blocked && !sending,
    action: !slot ? t("pickStart") : session ? t("lockPay") : t("signInBook"),
  };
}
