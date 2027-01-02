"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Pager } from "@/components/Pager";
import { Success } from "@/components/Success";
import { api, apiPage, setSession, toApiError, type ApiError } from "@/lib/api";
import type { MyBooking } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { BookingCard } from "./BookingCard";
import { Waitlist } from "./Waitlist";
import { CancelModal } from "./CancelModal";
import { CheckinModal } from "./CheckinModal";
import { MyTickets } from "./MyTickets";
import { MyExperiences } from "./MyExperiences";
import { ComplaintModal } from "./ComplaintModal";
import { RescheduleModal } from "./RescheduleModal";
import { ReviewModal } from "./ReviewModal";

export function MyBookings() {
  const t = useTranslations();
  const session = useSession();
  const [bookings, setBookings] = useState<MyBooking[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [done, setDone] = useState<string | null>(null);
  const [open, setOpen] = useState<{ id: string; action: "cancel" | "reschedule" | "checkin" | "review" | "complain" } | null>(null);
  const isCustomer = session?.user.role === "customer";

  const load = useCallback(async () => {
    if (!isCustomer) return;
    try {
      const { items, total } = await apiPage<MyBooking>(`/bookings/me?page=${page}`);
      // Link dari riwayat saldo bisa menunjuk booking di halaman lain, jadi diambil sendiri dan ditaruh di atas.
      const linked = window.location.hash.match(/^#booking-([0-9a-f-]{36})$/)?.[1];
      if (linked && page === 1 && !items.some((b) => b.id === linked)) {
        const found = await api<MyBooking>(`/bookings/${linked}`).catch(() => null);
        if (found) items.unshift(found);
      }
      setBookings(items);
      setTotal(total);
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [isCustomer, page]);
  useEffect(() => void load(), [load]);

  // Link dari riwayat saldo menunjuk satu booking, sedangkan daftarnya baru ada setelah dimuat.
  const loaded = bookings !== null;
  useEffect(() => {
    if (loaded) document.getElementById(window.location.hash.slice(1))?.scrollIntoView();
  }, [loaded]);

  function finished(message: string) {
    setOpen(null);
    setDone(message);
    void load();
  }

  // Diambil dari daftar, supaya modal yang terbuka ikut memakai data terbaru.
  const active = open && bookings?.find((b) => b.id === open.id);
  const close = () => setOpen(null);
  return (
    <div className="group/list grid max-w-3xl gap-4 py-4">
      <h1>{t("bookings.title")}</h1>
      <FormError error={error} />
      <Success>{done}</Success>
      {isCustomer && (
        <Link href="/complaints" className="btn-quiet min-h-11 justify-self-start">
          {t("complaints.title")}
        </Link>
      )}
      {session === null && (
        <Link href="/auth?next=/my-bookings" className="btn justify-self-start">
          {t("bookings.signIn")}
        </Link>
      )}
      {session && !isCustomer && <p className="glass-panel p-6">{t("bookings.customerOnly")}</p>}
      {isCustomer && !error && bookings === null && <p role="status">{t("bookings.loading")}</p>}
      {bookings?.length === 0 && (
        // Tersembunyi kalau di bawahnya ada tiket atau experience.
        <div className="grid gap-4 group-has-[[data-orders]]/list:hidden">
          <p className="text-lg">{t("bookings.empty")}</p>
          <Link href="/explore" className="btn justify-self-start">
            {t("bookings.find")}
          </Link>
        </div>
      )}
      {isCustomer && <MyTickets />}
      {isCustomer && <MyExperiences />}
      {isCustomer && <Waitlist />}
      <ul className="grid gap-3">
        {isCustomer && bookings?.map((b) => (
          <BookingCard
            key={b.id}
            booking={b}
            onReschedule={() => setOpen({ id: b.id, action: "reschedule" })}
            onCheckin={() => setOpen({ id: b.id, action: "checkin" })}
            onReview={() => setOpen({ id: b.id, action: "review" })}
            onCancel={() => setOpen({ id: b.id, action: "cancel" })}
            onComplain={() => setOpen({ id: b.id, action: "complain" })}
            onDone={finished}
          />
        ))}
      </ul>
      {isCustomer && <Pager page={page} total={total} size={20} onPage={setPage} />}
      {isCustomer && active && open.action === "reschedule" && <RescheduleModal booking={active} onClose={close} onDone={finished} />}
      {isCustomer && active && open.action === "checkin" && (
        <CheckinModal
          booking={active}
          onClose={() => {
            close();
            void load(); // Tiketnya mungkin baru saja di-scan.
          }}
        />
      )}
      {isCustomer && active && open.action === "review" && <ReviewModal booking={active} onClose={close} onDone={finished} />}
      {isCustomer && active && open.action === "complain" && <ComplaintModal booking={active} onClose={close} onDone={finished} />}
      {isCustomer && active?.cancel_quote && open?.action === "cancel" && (
        <CancelModal booking={active} quote={active.cancel_quote} onClose={close} onDone={finished} onStale={() => void load()} />
      )}
    </div>
  );
}
