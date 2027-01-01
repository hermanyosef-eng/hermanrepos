"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { PinInput } from "@/components/PinInput";
import { TicketScanner } from "@/components/TicketScanner";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { BOOKING_BADGE } from "@/lib/status";
import type { ScanResult, StaffBooking, StaffDay, StaffSession } from "@/lib/types";
import { usePoll } from "@/lib/usePoll";

const REFRESH_MS = 30_000;
const keyOf = (code: string) => `lockinspace.staff.${code}`;

function readSession(code: string): StaffSession | null {
  try {
    const saved = JSON.parse(sessionStorage.getItem(keyOf(code)) ?? "null") as StaffSession | null;
    return saved && Date.parse(saved.expires_at) > Date.now() ? saved : null;
  } catch {
    return null;
  }
}

/**
 * Portal staf: PIN lalu daftar booking hari ini. Sesinya di sessionStorage, jadi hilang saat tab ditutup dan tidak menyentuh login
 * akun di browser yang sama. Karena itu useSubmit tidak dipakai di sini: 401-nya menghapus sesi akun.
 */
export function StaffPortal({ code }: { code: string }) {
  const [token, setToken] = useState<string | null>();
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => setToken(readSession(code)?.token ?? null), [code]);

  const close = useCallback(
    (reason: ApiError | null) => {
      sessionStorage.removeItem(keyOf(code));
      setToken(null);
      setError(reason);
    },
    [code],
  );
  if (token === undefined) return null;
  if (token) return <Today code={code} token={token} onClose={close} />;
  return (
    <PinForm
      code={code}
      reason={error}
      onOpen={(session) => {
        sessionStorage.setItem(keyOf(code), JSON.stringify(session));
        setError(null);
        setToken(session.token);
      }}
    />
  );
}

function PinForm({ code, reason, onOpen }: { code: string; reason: ApiError | null; onOpen: (session: StaffSession) => void }) {
  const t = useTranslations("webCheckin");
  const [pin, setPin] = useState("");
  const [error, setError] = useState(reason);
  const [busy, setBusy] = useState(false);
  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      onOpen(await api<StaffSession>(`/staff/checkin/${encodeURIComponent(code)}/verify`, { method: "POST", body: { pin } }));
    } catch (err) {
      setError(toApiError(err));
      setPin("");
      setBusy(false);
    }
  }
  return (
    <form onSubmit={(e) => void submit(e)} className="glass-panel mx-auto mt-4 grid max-w-md grid-cols-1 gap-5 p-6 sm:p-10">
      <div>
        <h1>{t("portalTitle")}</h1>
        <p className="mt-2 text-zinc-600 dark:text-zinc-300">{t("portalNote")}</p>
      </div>
      <PinInput label={t("pin")} value={pin} onChange={setPin} autoFocus />
      <FormError error={error} />
      <button className="btn min-h-14 text-lg" disabled={busy || pin.length !== 6}>
        {t("enter")}
      </button>
    </form>
  );
}

function Today({ code, token, onClose }: { code: string; token: string; onClose: (reason: ApiError | null) => void }) {
  const t = useTranslations("webCheckin");
  const f = useFormat();
  const base = `/staff/checkin/${encodeURIComponent(code)}/bookings`;
  const [day, setDay] = useState<StaffDay | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState("");

  const request = useCallback(
    async (path: string, method: "GET" | "POST", apply: (data: never) => void) => {
      try {
        apply(await api<never>(path, { method, headers: { Authorization: `Bearer ${token}` } }));
        setError(null);
      } catch (err) {
        const apiErr = toApiError(err);
        if (apiErr.status === 401) onClose(apiErr);
        else setError(apiErr);
      }
    },
    [token, onClose],
  );
  const load = useCallback(() => request(base, "GET", (data: StaffDay) => setDay(data)), [request, base]);
  usePoll(load, REFRESH_MS);

  async function arrive(id: string) {
    setBusy(id);
    await request(`${base}/${id}`, "POST", (row: StaffBooking) => setDay((old) => old && { ...old, bookings: old.bookings.map((b) => (b.id === id ? row : b)) }));
    setBusy("");
  }

  return (
    <div className="grid grid-cols-1 gap-5">
      <div className="flex flex-wrap items-end justify-between gap-3 px-1">
        <div className="min-w-0">
          <h1 dir="auto" className="wrap-anywhere">
            {day?.space_title ?? t("portalTitle")}
          </h1>
          {day && <p role="status">{t("todayCount", { count: day.bookings.length })}</p>}
        </div>
        <button type="button" className="btn-quiet min-h-11 px-6" onClick={() => onClose(null)}>
          {t("leave")}
        </button>
      </div>
      <FormError error={error} />
      <TicketScanner
        scan={(ticket) =>
          api<ScanResult>(`/staff/checkin/${encodeURIComponent(code)}/tickets`, { method: "POST", headers: { Authorization: `Bearer ${token}` }, body: { token: ticket } }).catch((err: unknown) => {
            if (toApiError(err).status === 401) onClose(toApiError(err));
            throw err;
          })
        }
      />
      {!day && !error && <p role="status">{t("loading")}</p>}
      {day?.bookings.length === 0 && <p className="glass-panel p-6 sm:p-8">{t("todayEmpty")}</p>}
      <ul className="grid grid-cols-1 gap-4">
        {day?.bookings.map((b) => (
          <Row key={b.id} booking={b} busy={busy === b.id} onArrive={() => void arrive(b.id)} time={(iso) => f.clockIn(day.timezone, iso)} />
        ))}
      </ul>
    </div>
  );
}

function Row({ booking: b, busy, onArrive, time }: { booking: StaffBooking; busy: boolean; onArrive: () => void; time: (iso: string) => string }) {
  const t = useTranslations("webCheckin");
  const status = useTranslations("bookings");
  const name = b.customer_display_name || t("unknownCustomer");
  return (
    <li className="glass-panel grid grid-cols-1 items-center gap-4 p-5 sm:grid-cols-[1fr_auto] sm:p-6">
      <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <p className="text-2xl font-semibold tabular-nums">
            <bdi>
              {time(b.start_at)} – {time(b.end_at)}
            </bdi>
          </p>
          {b.status !== "CONFIRMED" && <span className={BOOKING_BADGE[b.status]}>{status(`status${b.status}`)}</span>}
        </div>
        <h2 dir="auto" className="mt-1 wrap-anywhere">
          {name}
        </h2>
        <p dir="auto" className="wrap-anywhere">
          {b.room_name}
        </p>
        <p className="text-sm text-zinc-600 dark:text-zinc-300">
          <bdi>{b.booking_code}</bdi>
        </p>
      </div>
      {b.status === "CONFIRMED" ? (
        <button type="button" className="btn min-h-16 px-10 text-lg" disabled={busy} aria-label={t("arriveAria", { name })} onClick={onArrive}>
          {t("arrive")}
        </button>
      ) : (
        b.checked_in_at && <p className="font-semibold text-emerald-800 dark:text-emerald-300">{t("arrivedAt", { time: time(b.checked_in_at) })}</p>
      )}
    </li>
  );
}
