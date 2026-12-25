"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { SplitPane } from "@/components/SplitPane";
import { TicketList } from "@/components/TicketList";
import { TicketThread } from "@/components/TicketThread";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { CATEGORIES, STATUSES } from "@/lib/tickets";
import type { Session, Ticket, TicketCategory, TicketStatus } from "@/lib/types";
import { useAdminSession } from "@/lib/useAdminSession";
import { usePoll } from "@/lib/usePoll";

export function AdminTickets() {
  const session = useAdminSession();
  const selected = useSearchParams().get("t");
  return session && <Tickets session={session} selected={selected} />;
}

function Tickets({ session, selected }: { session: Session; selected: string | null }) {
  const t = useTranslations("tickets");
  const common = useTranslations("common");
  const token = session.access_token;
  const [status, setStatus] = useState<TicketStatus | "">("");
  const [category, setCategory] = useState<TicketCategory | "">("");
  // Hasil disimpan bersama filternya, supaya jawaban yang terlambat dari filter lama tidak tampil.
  const [result, setResult] = useState<{ query: string; tickets: Ticket[] } | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const query = new URLSearchParams({ status, category }).toString();
  const tickets = result?.query === query ? result.tickets : null;

  const load = useCallback(async () => {
    try {
      const list = await api<Ticket[]>(`/admin/tickets?${query}`, { token });
      setResult({ query, tickets: list });
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [token, query]);
  usePoll(load, 15_000);

  return (
    <div className="grid gap-5">
      <div className="flex flex-wrap items-center gap-2">
        <div role="group" aria-label={t("filterStatus")} className="flex flex-wrap gap-2">
          {(["", ...STATUSES] as const).map((value) => (
            <button
              key={value}
              type="button"
              aria-pressed={status === value}
              onClick={() => setStatus(value)}
              className="glass-pill px-4 py-2 font-semibold transition-all duration-300 active:scale-[0.98] aria-pressed:bg-brand aria-pressed:text-on-brand"
            >
              {value ? t(`status${value}`) : common("all")}
            </button>
          ))}
        </div>
        <select aria-label={t("filterCategory")} value={category} onChange={(e) => setCategory(e.target.value as TicketCategory | "")} className="glass-input w-auto py-2 sm:ms-auto">
          <option value="">{t("allCategories")}</option>
          {CATEGORIES.map((c) => (
            <option key={c} value={c}>
              {t(`category-${c}`)}
            </option>
          ))}
        </select>
      </div>
      <FormError error={error} />
      <SplitPane
        showDetail={!!selected}
        list={
          <>
            {tickets === null && !error && <p className="p-4">{t("loading")}</p>}
            {tickets?.length === 0 && <p className="p-4 text-zinc-500 dark:text-zinc-400">{status || category ? t("emptyFilter") : t("emptyInbox")}</p>}
            {tickets && <TicketList tickets={tickets} selected={selected} base="/admin/tickets" showUser />}
          </>
        }
        detail={
          selected ? (
            <TicketThread key={selected} id={selected} session={session} back="/admin/tickets" onChanged={load} />
          ) : (
            <p className="m-auto p-6 text-zinc-500 dark:text-zinc-400">{t("pickAdmin")}</p>
          )
        }
      />
    </div>
  );
}
