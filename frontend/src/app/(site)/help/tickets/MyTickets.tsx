"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { SplitPane } from "@/components/SplitPane";
import { TicketList } from "@/components/TicketList";
import { TicketThread } from "@/components/TicketThread";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { isAdmin } from "@/lib/roles";
import type { Session, Ticket } from "@/lib/types";
import { usePoll } from "@/lib/usePoll";
import { useSession } from "@/lib/useSession";

export function MyTickets() {
  const t = useTranslations("tickets");
  const session = useSession();
  const selected = useSearchParams().get("t");
  if (session === undefined) return null;
  if (session && !isAdmin(session.user.role)) return <Tickets session={session} selected={selected} />;
  return (
    <div className="grid justify-items-start gap-5 py-4">
      <h1>{t("title")}</h1>
      {session ? (
        <>
          <p>{t("adminNote")}</p>
          <Link href={selected ? `/admin/tickets?t=${selected}` : "/admin/tickets"} className="btn">
            {t("openInbox")}
          </Link>
        </>
      ) : (
        <>
          <p>{t("signInNote")}</p>
          <Link href={`/auth?next=${encodeURIComponent(selected ? `/help/tickets?t=${selected}` : "/help/tickets")}`} className="btn">
            {t("signIn")}
          </Link>
        </>
      )}
    </div>
  );
}

function Tickets({ session, selected }: { session: Session; selected: string | null }) {
  const t = useTranslations("tickets");
  const token = session.access_token;
  const [tickets, setTickets] = useState<Ticket[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  const load = useCallback(async () => {
    try {
      setTickets(await api<Ticket[]>("/tickets/me", { token }));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [token]);
  usePoll(load, 15_000);

  return (
    <div className="grid gap-5 py-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1>{t("title")}</h1>
        <Link href="/help" className="btn">
          {t("create")}
        </Link>
      </div>
      <FormError error={error} />
      <SplitPane
        showDetail={!!selected}
        list={
          <>
            {tickets === null && !error && <p className="p-4">{t("loading")}</p>}
            {tickets?.length === 0 && <p className="p-4 text-zinc-500 dark:text-zinc-400">{t("empty")}</p>}
            {tickets && <TicketList tickets={tickets} selected={selected} base="/help/tickets" />}
          </>
        }
        detail={
          selected ? (
            <TicketThread key={selected} id={selected} session={session} back="/help/tickets" onChanged={load} />
          ) : (
            <p className="m-auto p-6 text-zinc-500 dark:text-zinc-400">{t("pick")}</p>
          )
        }
      />
    </div>
  );
}
