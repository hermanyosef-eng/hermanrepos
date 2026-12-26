"use client";

import { QRCodeSVG } from "qrcode.react";
import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { CheckinTicket, MyBooking } from "@/lib/types";

interface QrTicket extends CheckinTicket {
  checkin_token: string;
}

/** Tiket yang ditunjukkan ke pemilik space saat datang. Kode di bawah QR dipakai kalau kameranya tidak bisa membaca. */
export function CheckinModal({ booking: b, onClose }: { booking: MyBooking; onClose: () => void }) {
  const t = useTranslations("checkin");
  const f = useFormat();
  const common = useTranslations("common");
  const [ticket, setTicket] = useState<QrTicket | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    let current = true;
    api<QrTicket>(`/bookings/${b.id}/checkin-qr`)
      .then((data) => current && setTicket(data))
      .catch((err) => {
        if (!current) return;
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setError(apiErr);
      });
    return () => {
      current = false;
    };
  }, [b.id]);

  return (
    <Modal title={t("ticketTitle")} onClose={onClose}>
      <FormError error={error} />
      {!ticket && !error && <p role="status">{t("loading")}</p>}
      {ticket && (
        <>
          <div className="grid justify-items-center gap-4 border-b border-dashed border-zinc-900/20 pb-5 text-center dark:border-white/20">
            {/* Latar putih dan tepi kosong tetap ada di dark mode, supaya QR-nya terbaca kamera. */}
            <div className="rounded-3xl bg-white p-4">
              <QRCodeSVG value={ticket.checkin_token} size={224} level="M" marginSize={1} title={t("qrAlt", { space: b.space_title })} className="h-auto w-56 max-w-full" />
            </div>
            <div>
              <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("backup")}</p>
              <p dir="ltr" className="font-mono text-lg font-semibold tracking-wide">
                {ticket.checkin_token.match(/.{1,4}/g)?.join(" ")}
              </p>
            </div>
          </div>
          <dl className="grid grid-cols-[auto_1fr] gap-x-5 gap-y-2">
            <dt className="text-zinc-600 dark:text-zinc-300">{t("room")}</dt>
            <dd dir="auto" className="font-semibold">{b.space_title}</dd>
            <dt className="text-zinc-600 dark:text-zinc-300">{t("schedule")}</dt>
            <dd>
              <bdi>{f.localTime(b.start_time, b.timezone)}</bdi>, {common("hours", { count: b.duration_hours })}
            </dd>
            {b.space_address && (
              <>
                <dt className="text-zinc-600 dark:text-zinc-300">{t("address")}</dt>
                <dd dir="auto">{b.space_address}</dd>
              </>
            )}
            {b.invoice_number && (
              <>
                <dt className="text-zinc-600 dark:text-zinc-300">{t("invoice")}</dt>
                <dd>
                  <bdi>{b.invoice_number}</bdi>
                </dd>
              </>
            )}
          </dl>
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("ticketNote")}</p>
        </>
      )}
      <button type="button" className="btn-quiet min-h-11 justify-self-start px-6" onClick={onClose}>
        {common("close")}
      </button>
    </Modal>
  );
}
