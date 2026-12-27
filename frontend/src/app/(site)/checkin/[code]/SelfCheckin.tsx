"use client";

import { CalendarClock, CircleCheckBig, MapPin } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { SelfCheckin as Info, SelfCheckinResult } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

export function SelfCheckin({ code }: { code: string }) {
  const t = useTranslations("webCheckin");
  const f = useFormat();
  const common = useTranslations("common");
  const path = `/checkin/${encodeURIComponent(code)}`;
  const [info, setInfo] = useState<Info | null>(null);
  const [loadError, setLoadError] = useState<ApiError | null>(null);
  const { error, busy, run } = useSubmit(() => undefined);

  const load = useCallback(async () => {
    try {
      setInfo(await api<Info>(path));
      setLoadError(null);
    } catch (err) {
      setLoadError(toApiError(err));
    }
  }, [path]);
  useEffect(() => void load(), [load]);

  const confirm = () =>
    void run(async () => {
      const booking = await api<SelfCheckinResult>(path, { method: "POST" });
      setInfo((old) => old && { ...old, booking });
      return "";
    });

  const b = info?.booking;
  const done = b?.status === "CHECKED_IN";
  const Icon = done ? CircleCheckBig : b ? MapPin : CalendarClock;
  return (
    <div className="glass-panel mx-auto mt-4 grid max-w-xl grid-cols-1 gap-5 p-6 sm:p-10">
      {!info && !loadError && <p role="status">{t("loading")}</p>}
      <FormError error={loadError} />
      {info && (
        <>
          <Icon className={`size-12 ${done ? "text-emerald-700 dark:text-emerald-300" : "text-brand"}`} strokeWidth={1.5} aria-hidden />
          <div aria-live="polite">
            <h1 className="wrap-anywhere">{t(done ? "doneTitle" : b ? "readyTitle" : "noneTitle", { space: info.space_title })}</h1>
            <p className="mt-2 text-zinc-600 dark:text-zinc-300">
              {done && b.checked_in_at
                ? t.rich("doneNote", { time: () => <bdi>{f.localTime(b.checked_in_at!, info.timezone)}</bdi> })
                : b
                  ? t("readyNote")
                  : info.next_start_time && info.opens_at
                    ? t.rich("nextNote", {
                        start: () => <bdi className="font-semibold">{f.localTime(info.next_start_time!, info.timezone)}</bdi>,
                        opens: () => <bdi className="font-semibold">{f.localTime(info.opens_at!, info.timezone)}</bdi>,
                      })
                    : t("noneNote")}
            </p>
          </div>
          {b && (
            <dl className="grid grid-cols-[auto_1fr] gap-x-5 gap-y-2 rounded-2xl bg-zinc-900/[0.05] p-4 dark:bg-white/10">
              <dt className="text-zinc-600 dark:text-zinc-300">{t("room")}</dt>
              <dd dir="auto" className="font-semibold wrap-anywhere">{b.space_title}</dd>
              <dt className="text-zinc-600 dark:text-zinc-300">{t("schedule")}</dt>
              <dd>
                <bdi>{f.localTime(b.start_time, info.timezone)}</bdi>, {common("hours", { count: b.duration_hours })}
              </dd>
            </dl>
          )}
          <FormError error={error} />
          {b && !done ? (
            <button type="button" className="btn min-h-14 text-lg" disabled={busy} onClick={confirm}>
              {t("confirm")}
            </button>
          ) : (
            <Link href="/my-bookings" className="btn-quiet min-h-11 justify-self-start px-6">
              {t("myBookings")}
            </Link>
          )}
        </>
      )}
    </div>
  );
}
