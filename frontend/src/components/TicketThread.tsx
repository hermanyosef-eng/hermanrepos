"use client";

import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { api, toApiError, type ApiError } from "@/lib/api";
import { isAdmin } from "@/lib/roles";
import { TICKET_BADGE } from "@/lib/status";
import { STATUSES } from "@/lib/tickets";
import type { Session, TicketDetail, TicketStatus } from "@/lib/types";
import { usePoll } from "@/lib/usePoll";
import { Thread } from "./Thread";
import { SenderBadge } from "./TicketList";

interface Props {
  id: string;
  session: Session;
  /** Alamat daftar tiket. */
  back: string;
  onChanged: () => Promise<void>;
}

/** Isi satu tiket. Admin melihat identitas pengirim dan bisa mengganti status. */
export function TicketThread({ id, session, back, onChanged }: Props) {
  const t = useTranslations("tickets");
  const token = session.access_token;
  const admin = isAdmin(session.user.role);
  const [ticket, setTicket] = useState<TicketDetail | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [actionError, setActionError] = useState<ApiError | null>(null);

  const load = useCallback(async () => {
    try {
      setTicket(await api<TicketDetail>(`/tickets/${id}`, { token }));
      setError(null);
    } catch (err) {
      setError(toApiError(err));
    }
  }, [id, token]);
  usePoll(load, 8_000);

  async function act(action: () => Promise<unknown>) {
    try {
      await action();
      setActionError(null);
    } catch (err) {
      setActionError(toApiError(err));
      return false;
    }
    await Promise.all([load(), onChanged()]);
    return true;
  }

  // Customer hanya perlu tahu bahwa itu tim kami, bukan admin yang mana.
  const senderName = (m: TicketDetail["messages"][number]) => (isAdmin(m.sender_role) && !admin ? t("team") : m.sender_name);

  return (
    <Thread
      header={
        <div className="flex items-center gap-3">
          <Link href={back} aria-label={t("back")} className="grid size-11 shrink-0 place-items-center rounded-full hover:bg-zinc-900/[0.07] lg:hidden dark:hover:bg-white/10">
            <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
          </Link>
          {ticket && (
            <div className="flex min-w-0 flex-1 flex-wrap items-center justify-between gap-x-4 gap-y-2">
              <div className="min-w-0">
                <h2 className="wrap-anywhere">{ticket.subject}</h2>
                <p className="text-sm text-zinc-500 dark:text-zinc-400">
                  {admin ? t("from", { category: t(`category-${ticket.category}`), name: ticket.user_name }) : t(`category-${ticket.category}`)}
                </p>
                {admin && (
                  <p className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
                    <SenderBadge guest={ticket.is_guest} />
                    {ticket.is_guest && (
                      <>
                        <a href={`mailto:${ticket.guest_email}`} dir="ltr" className="font-semibold wrap-anywhere underline-offset-4 hover:underline">
                          {ticket.guest_email}
                        </a>
                        <a href={`tel:${ticket.guest_phone?.replace(/[^+\d]/g, "")}`} dir="ltr" className="font-semibold underline-offset-4 hover:underline">
                          {ticket.guest_phone}
                        </a>
                      </>
                    )}
                  </p>
                )}
                {admin && ticket.is_guest && <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400">{t("guestReplyNote")}</p>}
              </div>
              {admin ? (
                <select
                  aria-label={t("statusLabel")}
                  value={ticket.status}
                  onChange={(e) => void act(() => api(`/admin/tickets/${id}/status`, { method: "PATCH", token, body: { status: e.target.value as TicketStatus } }))}
                  className="glass-input w-auto py-2"
                >
                  {STATUSES.map((s) => (
                    <option key={s} value={s}>
                      {t(`status${s}`)}
                    </option>
                  ))}
                </select>
              ) : (
                <span className={TICKET_BADGE[ticket.status]}>{t(`status${ticket.status}`)}</span>
              )}
            </div>
          )}
        </div>
      }
      bubbles={
        ticket?.messages.map((m) => ({
          id: m.id,
          mine: admin ? isAdmin(m.sender_role) : m.sender_id === session.user.id,
          name: m.sender_id === session.user.id ? undefined : senderName(m),
          body: m.body,
          created_at: m.created_at,
        })) ?? null
      }
      error={actionError ?? error}
      closed={error?.status === 404 ? t("notFound") : ticket?.status === "CLOSED" ? t("closed") : undefined}
      onSend={(body) => act(() => api(`/tickets/${id}/messages`, { method: "POST", token, body: { body } }))}
    />
  );
}
