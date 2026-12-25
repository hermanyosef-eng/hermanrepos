"use client";

import { usePathname, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { ownerNavId } from "@/lib/ownerNav";
import { canOwnSpaces } from "@/lib/roles";
import type { Analytics, CancellationDetail, Finance } from "@/lib/types";
import { useSession } from "@/lib/useSession";
import { useOwner } from "../OwnerShell";
import { BookingsTab } from "./BookingsTab";
import { FinanceTab } from "./FinanceTab";
import { OverviewTab } from "./OverviewTab";

interface Data {
  analytics: Analytics;
  finance: Finance;
  cancellations: CancellationDetail[];
}

export function OwnerDashboard() {
  const t = useTranslations("owner");
  const session = useSession();
  const token = canOwnSpaces(session?.user) ? session?.access_token : undefined;
  const tab = ownerNavId(usePathname(), useSearchParams());
  const { setWaiting } = useOwner();
  const [data, setData] = useState<Data | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  const load = useCallback(async () => {
    if (!token) return;
    try {
      const [analytics, finance, cancellations] = await Promise.all([
        api<Analytics>("/owner/analytics", { token }),
        api<Finance>("/owner/finance", { token }),
        api<CancellationDetail[]>("/owner/cancellations", { token }),
      ]);
      setWaiting(cancellations);
      setData({ analytics, finance, cancellations });
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [token, setWaiting]);
  useEffect(() => void load(), [load]);

  if (!token) return null; // OwnerShell menampilkan tombol masuk.
  return (
    <div className="grid grid-cols-1 gap-5">
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && tab === "overview" && <OverviewTab data={data.analytics} />}
      {data && tab === "bookings" && <BookingsTab transactions={data.finance.transactions} cancellations={data.cancellations} token={token} onChanged={load} />}
      {data && tab === "finance" && <FinanceTab data={data.finance} />}
    </div>
  );
}
