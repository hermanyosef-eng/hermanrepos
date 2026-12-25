"use client";

import { MessageSquare } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { api } from "@/lib/api";
import type { ConversationView } from "@/lib/types";
import { countUnread, onUnread } from "@/lib/unread";
import { usePoll } from "@/lib/usePoll";
import { CountBadge } from "./CountBadge";

const POLL_MS = 15_000;

/** Pintasan ke /messages dengan jumlah pesan yang belum dibaca. */
export function MessageBox({ token }: { token: string }) {
  const t = useTranslations("nav");
  const [unread, setUnread] = useState(0);
  const pathname = usePathname();
  const reading = pathname === "/messages";

  const load = useCallback(async () => {
    if (reading) return; // Angkanya dikirim halaman Pesan.
    try {
      setUnread(countUnread(await api<ConversationView[]>("/conversations", { token })));
    } catch {
      // Angka terakhir tetap ditampilkan; polling berikutnya mencoba lagi.
    }
  }, [token, reading]);
  usePoll(load, POLL_MS, pathname);
  useEffect(() => onUnread(setUnread), []);

  return (
    <Link
      href="/messages"
      title={t("messages")}
      aria-label={unread ? t("messagesUnread", { count: unread }) : t("messages")}
      aria-current={reading ? "page" : undefined}
      className="relative grid size-11 shrink-0 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] aria-[current=page]:bg-zinc-900/[0.08] dark:hover:bg-white/10 dark:aria-[current=page]:bg-white/[0.12]"
    >
      <MessageSquare className="size-5" strokeWidth={1.5} aria-hidden />
      <CountBadge count={unread} />
    </Link>
  );
}
