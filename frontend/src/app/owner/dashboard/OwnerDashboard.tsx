"use client";

import { useSearchParams } from "next/navigation";
import { usePath } from "@/lib/usePath";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, apiCounted, setSession, toApiError, type ApiError } from "@/lib/api";
import { ownerNavId } from "@/lib/ownerNav";
import { canOwnSpaces } from "@/lib/roles";
import type { Analytics, CancellationDetail, Finance } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useOwner } from "../OwnerShell";
import { BookingsTab } from "./BookingsTab";
import { OverviewTab } from "./OverviewTab";

interface Data {
  analytics: Analytics;
  finance: Finance;
  cancellations: CancellationDetail[];
}

export function OwnerDashboard() {
  const t = useTranslations("owner");
  const session = useSession();
  const allowed = canOwnSpaces(session?.user);
  const tab = ownerNavId(usePath(), useSearchParams());
  const { setWaiting } = useOwner();
  const [data, setData] = useState<Data | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);

  const load = useCallback(async () => {
    if (!allowed) return;
    try {
      const [analytics, finance, cancellations] = await Promise.all([
        api<Analytics>("/owner/analytics"),
        apiCounted<Finance>(`/owner/finance?page=${page}`),
        api<CancellationDetail[]>("/owner/cancellations"),
      ]);
      setWaiting(cancellations);
      setData({ analytics, finance: finance.data, cancellations });
      setTotal(finance.total);
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [allowed, setWaiting, page]);
  useEffect(() => void load(), [load]);

  if (!allowed) return null; // OwnerShell menampilkan tombol masuk.
  return (
    <div className="grid grid-cols-1 gap-5">
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && tab === "overview" && <OverviewTab data={data.analytics} />}
      {data && tab === "bookings" && <BookingsTab transactions={data.finance.transactions} cancellations={data.cancellations} onChanged={load} pager={{ page, total, size: 20, onPage: setPage }} />}
    </div>
  );
}
