"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { api, toApiError, type ApiError } from "./api";
import { dateIn, hoursOn } from "./hours";
import { newKey } from "./newKey";
import type { PaymentMethod, Price, Room, SlotOption, Space, SpaceAddon } from "./types";
import { useSession } from "./useSession";

const MAX_DURATION = 72; // Sama dengan MaxDurationHours di booking-service.


const isVoucherError = (err: ApiError) => err.code.startsWith("VOUCHER_");

/** State dan aksi booking satu space: room, tanggal, durasi, slot, lalu lanjut ke pembayaran. */
export function useBooking(space: Space, returnTo: string) {
  const t = useTranslations("booking");
  const router = useRouter();
  const session = useSession();
  // Diisi setelah mount supaya hasil render server dan browser tidak berbeda.
  const [earliest, setEarliest] = useState("");
  const [date, setDate] = useState("");
  const asked = useSearchParams().get("room");
  const [room, setRoom] = useState(space.rooms.find((r) => r.id === asked) ?? space.rooms[0]);
  const [hours, setHours] = useState(room.min_duration_hours);
  const [slot, setSlot] = useState<SlotOption | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);
  const [error, setError] = useState<ApiError | null>(null);
  const [sending, setSending] = useState(false);
  // Tautan dari halaman promo membawa kodenya; tetap diperiksa backend seperti kode yang diketik.
  const promo = useSearchParams().get("voucher");
  const [voucher, setVoucher] = useState(promo?.trim().toUpperCase().slice(0, 32) ?? "");
  // Kosong berarti backend memakai pilihan pertama.
  const [method, setMethod] = useState<PaymentMethod | "">("");
  const [voucherError, setVoucherError] = useState<ApiError | null>(null);
  const [quote, setQuote] = useState<{ key: string; price: Price } | null>(null);
  const [menu, setMenu] = useState<SpaceAddon[]>([]);
  const [quantities, setQuantities] = useState<Record<string, number>>({});
  // Pembelian paket jam yang dipakai membayar booking ini; kosong berarti bayar biasa.
  const [packageId, setPackageId] = useState("");
  // Hanya jumlah yang dikirim; harganya selalu dari backend.
  const addons = JSON.stringify(Object.entries(quantities).filter(([, n]) => n > 0).map(([addon_id, quantity]) => ({ addon_id, quantity })));

  useEffect(() => {
    api<SpaceAddon[]>(`/spaces/${space.id}/addons`)
      .then((list) => setMenu(Array.isArray(list) ? list : []))
      .catch(() => undefined); // Tanpa menu, booking tetap bisa jalan.
  }, [space.id]);

  useEffect(() => {
    // Booking paling cepat untuk besok. Hari tutup dilompati.
    const week = Array.from({ length: 7 }, (_, i) => dateIn(space.timezone, i + 1));
    setEarliest(week[0]);
    setDate(week.find((d) => hoursOn(space.operating_hours, d)) ?? week[0]);
  }, [space.timezone, space.operating_hours]);

  // Pilihan yang sama dikirim ulang dengan kunci yang sama, misalnya setelah koneksi putus, jadi tidak menjadi dua booking.
  const request = useRef({ selection: "", id: "" });

  // Harga selalu dihitung backend: diskon, biaya admin, dan pajaknya tidak pernah ditebak di sini.
  const key = slot && [room.id, slot.start_time, slot.end_time, voucher, method, addons, packageId].join("|");
  useEffect(() => {
    if (!slot || !key) return;
    const abort = new AbortController();
    const body = { space_id: space.id, room_id: room.id, start_time: slot.start_time, end_time: slot.end_time, voucher_code: voucher, payment_method: method, addons: JSON.parse(addons) as unknown, package_id: packageId || undefined };
    api<Price>("/bookings/calculate", { method: "POST", body, signal: abort.signal })
      .then((price) => setQuote({ key, price }))
      .catch((err: unknown) => {
        if (abort.signal.aborted) return;
        const apiErr = toApiError(err);
        if (voucher && isVoucherError(apiErr)) {
          setVoucherError(apiErr);
          setVoucher(""); // Harga dihitung ulang tanpa voucher.
        } else {
          if (packageId) setPackageId(""); // Paketnya tidak bisa dipakai untuk jadwal ini.
          setError(apiErr);
        }
      });
    return () => abort.abort();
  }, [key, slot, voucher, method, addons, packageId, room.id, space.id]);

  const durations = Array.from({ length: 6 }, (_, i) => room.min_duration_hours + i * room.duration_step_hours).filter(
    (d) => d <= MAX_DURATION,
  );

  function change(update: () => void) {
    update();
    setSlot(null); // Slot lama belum tentu tersedia untuk pilihan baru.
    setError(null);
  }

  async function book() {
    if (!slot || !key) return;
    if (!session) {
      // Room yang dipilih tetap terpilih setelah masuk.
      const back = space.rooms.length > 1 ? `${returnTo}?room=${room.id}` : returnTo;
      router.push(`/auth?next=${encodeURIComponent(back)}`);
      return;
    }
    setSending(true);
    if (request.current.selection !== key) request.current = { selection: key, id: newKey() };
    setError(null);
    try {
      const res = await api<{ payment_url: string }>("/bookings", {
        method: "POST",
        headers: { "Idempotency-Key": request.current.id },
        body: { space_id: space.id, room_id: room.id, start_time: slot.start_time, end_time: slot.end_time, voucher_code: voucher, payment_method: method, addons: JSON.parse(addons) as unknown, package_id: packageId || undefined },
      });
      window.location.assign(res.payment_url);
    } catch (err) {
      const apiErr = toApiError(err);
      setSending(false);
      const waiting = apiErr.code === "BOOKING_IN_PROGRESS";
      // Ditolak backend, jadi percobaan berikutnya adalah permintaan baru.
      if (apiErr.status >= 400 && apiErr.status < 500 && !waiting) request.current = { selection: "", id: "" };
      if (isVoucherError(apiErr)) {
        // Kuotanya habis atau masanya lewat sejak harga dihitung. Slotnya sendiri masih kosong.
        setVoucherError(apiErr);
        setVoucher("");
        return;
      }
      setError(apiErr);
      if (apiErr.code.startsWith("ADDON_")) return; // Slotnya masih kosong; yang perlu diubah pesanannya.
      if (waiting || apiErr.code === "TOO_MANY_UNPAID") return; // Slotnya sendiri tidak bermasalah.
      if (apiErr.code === "BOOKING_TOO_SOON") setEarliest(dateIn(space.timezone, 1)); // Hari berganti selama halaman terbuka.
      if (apiErr.status === 400 || apiErr.status === 409 || apiErr.status === 422) {
        setSlot(null);
        setRefreshKey((k) => k + 1);
      }
    }
  }

  const blocked =
    session && session.user.role !== "customer" ? t("wrongRole") : session?.user.id === space.provider_id ? t("ownSpace") : null;
  return {
    room,
    spaceId: space.id,
    /** Tanggal pertama yang bisa dibooking. */
    earliest,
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
    /** null selama harganya belum dihitung. Angka sebelumnya tetap dipakai selama menghitung ulang. */
    price: slot && quote ? quote.price : null,
    pricing: !!slot && quote?.key !== key,
    voucherError,
    method,
    pickMethod: setMethod,
    menu: packageId ? [] : menu,
    packageId,
    pickPackage: (id: string) => {
      setPackageId(id);
      setQuantities({});
      setVoucher("");
      setError(null);
    },
    quantities,
    setQuantity: (id: string, count: number) => {
      setError(null);
      setQuantities((q) => ({ ...q, [id]: count }));
    },
    applyVoucher: (code: string) => {
      setVoucherError(null);
      setVoucher(code.trim().toUpperCase());
    },
    book,
    canBook: !!slot && quote?.key === key && !blocked && !sending,
    action: !slot ? t("pickStart") : session ? t("lockPay") : t("signInBook"),
  };
}
