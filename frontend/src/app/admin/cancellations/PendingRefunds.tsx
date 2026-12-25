"use client";

import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { CancelResponse } from "@/components/CancelResponse";
import { FormError } from "@/components/FormError";
import { Success } from "@/components/Success";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { AdminNotifications } from "@/lib/types";
import { useAdminSession } from "@/lib/useAdminSession";
import { REFUNDS_CHANGED } from "@/lib/usePendingRefunds";
import { ROW } from "../row";

/** Pembatalan yang harus diputuskan admin karena salah satu pihak nonaktif. */
export function PendingRefunds() {
  const session = useAdminSession();
  return session && <Content token={session.access_token} />;
}

function Content({ token }: { token: string }) {
  const t = useTranslations();
  const f = useFormat();
  const [data, setData] = useState<AdminNotifications | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      setData(await api<AdminNotifications>("/admin/notifications", { token }));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [token]);
  useEffect(() => void load(), [load]);

  function finished(message: string) {
    setDone(message);
    void load();
    window.dispatchEvent(new Event(REFUNDS_CHANGED));
  }

  return (
    <section className="glass-panel grid gap-3 p-6 sm:p-8">
      <h2 className="flex items-center gap-3">
        {t("admin.refunds")}
        {!!data?.count && <span className="rounded-full bg-danger px-2 text-sm text-white">{data.count}</span>}
      </h2>
      <FormError error={error} />
      <Success>{done}</Success>
      {data?.count === 0 && <p>{t("admin.noRefunds")}</p>}
      <ul>
        {data?.cancellations.map((c) => (
          <li key={c.id} className={ROW}>
            <div className="min-w-0 flex-1 basis-64">
              <p className="font-semibold">{c.booking.space_title}</p>
              <p>
                {f.dateTime(c.booking.start_time)}, {t("common.hours", { count: c.booking.duration_hours })}, {f.rupiah(c.booking.total_price)}
              </p>
              <p>
                {t("admin.parties", { customer: c.customer_name || "-", owner: c.owner_name || "-" })}
              </p>
              <p className="wrap-anywhere">
                {c.requester_role === "customer" ? t("admin.requestedCustomer", { reason: c.reason }) : t("admin.requestedOwner", { reason: c.reason })}
              </p>
            </div>
            <CancelResponse id={c.id} label={c.booking.space_title} token={token} onDone={finished} />
          </li>
        ))}
      </ul>
    </section>
  );
}
