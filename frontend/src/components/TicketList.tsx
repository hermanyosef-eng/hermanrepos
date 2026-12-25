import Link from "next/link";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import { TICKET_BADGE } from "@/lib/status";
import type { Ticket } from "@/lib/types";
import { PANE_ITEM } from "./SplitPane";

/** Membedakan pengirim tanpa akun dari user terdaftar. */
export function SenderBadge({ guest }: { guest: boolean }) {
  const t = useTranslations("tickets");
  return <span className={`shrink-0 ${guest ? "badge-warning" : "badge-brand"}`}>{t(guest ? "guest" : "registered")}</span>;
}

/** Daftar tiket di panel kiri. showUser menampilkan pengirimnya untuk admin. */
export function TicketList({ tickets, selected, base, showUser = false }: { tickets: Ticket[]; selected: string | null; base: string; showUser?: boolean }) {
  const t = useTranslations("tickets");
  const f = useFormat();
  return (
    <ul aria-label={t("list")} className="grid grid-cols-1 gap-1">
      {tickets.map((ticket) => (
        <li key={ticket.id}>
          <Link href={`${base}?t=${ticket.id}`} aria-current={ticket.id === selected} className={PANE_ITEM}>
            <span className="flex items-baseline justify-between gap-3">
              <span className="truncate font-semibold">{ticket.subject}</span>
              <time className="shrink-0 text-xs text-zinc-500 dark:text-zinc-400" dateTime={ticket.updated_at}>
                {f.shortTime(ticket.updated_at)}
              </time>
            </span>
            {showUser && (
              <span className="flex min-w-0 items-center justify-between gap-3 text-sm">
                <span className="truncate" dir="auto">
                  {ticket.user_name}
                </span>
                <SenderBadge guest={ticket.is_guest} />
              </span>
            )}
            {showUser && ticket.is_guest && (
              <span className="text-sm wrap-anywhere text-zinc-600 dark:text-zinc-300">
                <bdi dir="ltr">{ticket.guest_email}</bdi>, <bdi dir="ltr">{ticket.guest_phone}</bdi>
              </span>
            )}
            <span className="flex items-center justify-between gap-3 text-sm text-zinc-500 dark:text-zinc-400">
              <span>{t(`category-${ticket.category}`)}</span>
              <span className={TICKET_BADGE[ticket.status]}>{t(`status${ticket.status}`)}</span>
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
