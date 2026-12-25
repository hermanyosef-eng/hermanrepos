"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { CancelRequestModal } from "@/components/CancelRequestModal";
import { CancelResponse } from "@/components/CancelResponse";
import { ContactOwnerButton } from "@/components/ContactOwnerButton";
import { FormError } from "@/components/FormError";
import { InactiveButton } from "@/components/InactiveButton";
import { Success } from "@/components/Success";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { BOOKING_BADGE } from "@/lib/status";
import type { MyBooking } from "@/lib/types";
import { useSession } from "@/lib/useSession";

export function MyBookings() {
  const t = useTranslations();
  const session = useSession();
  const [bookings, setBookings] = useState<MyBooking[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const [cancelling, setCancelling] = useState<MyBooking | null>(null);
  const isCustomer = session?.user.role === "customer";
  const token = isCustomer ? session.access_token : undefined;

  const load = useCallback(async () => {
    if (!token) return;
    try {
      setBookings(await api<MyBooking[]>("/bookings/me", { token }));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [token]);
  useEffect(() => void load(), [load]);

  // Link dari riwayat saldo menunjuk satu booking, sedangkan daftarnya baru ada setelah dimuat.
  const loaded = bookings !== null;
  useEffect(() => {
    if (loaded) document.getElementById(window.location.hash.slice(1))?.scrollIntoView();
  }, [loaded]);

  function finished(message: string) {
    setCancelling(null);
    setDone(message);
    void load();
  }

  return (
    <div className="grid max-w-3xl gap-4 py-4">
      <h1>{t("bookings.title")}</h1>
      <FormError error={error} />
      <Success>{done}</Success>
      {session === null && (
        <Link href="/auth?next=/my-bookings" className="btn justify-self-start">
          {t("bookings.signIn")}
        </Link>
      )}
      {session && !isCustomer && <p className="glass-panel p-6">{t("bookings.customerOnly")}</p>}
      {token && !error && bookings === null && <p role="status">{t("bookings.loading")}</p>}
      {bookings?.length === 0 && (
        <>
          <p className="text-lg">{t("bookings.empty")}</p>
          <Link href="/explore" className="btn justify-self-start">
            {t("bookings.find")}
          </Link>
        </>
      )}
      <ul className="grid gap-3">
        {token && bookings?.map((b) => <BookingCard key={b.id} booking={b} token={token} onCancel={() => setCancelling(b)} onDone={finished} />)}
      </ul>
      {token && cancelling && (
        <CancelRequestModal bookingId={cancelling.id} spaceTitle={cancelling.space_title} token={token} onClose={() => setCancelling(null)} onDone={finished}>
          {cancelling.space_available
            ? t("bookings.cancelByOwner")
            : t("bookings.cancelByAdmin")}
        </CancelRequestModal>
      )}
    </div>
  );
}

function BookingCard({ booking: b, token, onCancel, onDone }: { booking: MyBooking; token: string; onCancel: () => void; onDone: (m: string) => void }) {
  const t = useTranslations();
  const f = useFormat();
  const c = b.cancellation;
  const waiting = !!c?.status.startsWith("PENDING");
  const canCancel = b.status === "CONFIRMED" && !waiting && new Date(b.end_time) > new Date();
  return (
    <li id={`booking-${b.id}`} className="glass-panel relative grid scroll-mt-28 gap-4 p-5 transition-all duration-300 has-[h2_a:hover]:bg-white/85 dark:has-[h2_a:hover]:bg-zinc-900/75">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2>
            {b.space_slug ? (
              // Area klik link diperluas ke seluruh kartu; tombol di bawah berada di atasnya.
              <Link href={`/spaces/${b.space_slug}`} className="after:absolute after:inset-0 after:rounded-[28px]">
                {b.space_title}
              </Link>
            ) : (
              b.space_title
            )}
          </h2>
          <p className="text-zinc-500 dark:text-zinc-400">{f.dateTime(b.start_time)}, {t("common.hours", { count: b.duration_hours })}</p>
          <p className="font-semibold">{f.rupiah(b.total_price)}</p>
        </div>
        <span className={BOOKING_BADGE[b.status]}>{t(`bookings.status${b.status}`)}</span>
      </div>
      {c && (
        <div className={`relative z-10 grid gap-3 rounded-2xl p-4 ${waiting ? "bg-amber-500/15" : "bg-zinc-900/[0.05] dark:bg-white/10"}`}>
          <div>
            <p className="font-semibold">{t(`bookings.cancel${c.status}`)}</p>
            <p className="wrap-anywhere">{t("bookings.reason", { reason: c.reason })}</p>
          </div>
          {c.status === "PENDING_CUSTOMER" && <CancelResponse id={c.id} label={b.space_title} token={token} onDone={onDone} />}
        </div>
      )}
      <div className="flex flex-wrap items-center gap-3">
        {b.space_available ? (
          <Link href={`/spaces/${b.space_slug}`} aria-label={t("bookings.againAria", { space: b.space_title })} className="btn relative z-10 px-5 py-2">
            {t("bookings.again")}
          </Link>
        ) : (
          <InactiveButton className="relative z-10 px-5 py-2" />
        )}
        {b.space_available && <ContactOwnerButton spaceId={b.space_id} spaceTitle={b.space_title} returnTo="/my-bookings" className="relative z-10" />}
        {canCancel && (
          <button type="button" className="btn-quiet relative z-10" aria-label={t("cancellation.requestAria", { space: b.space_title })} onClick={onCancel}>
            {t("cancellation.request")}
          </button>
        )}
      </div>
    </li>
  );
}
