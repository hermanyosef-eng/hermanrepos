"use client";

import { Bell } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useCallback, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { api, setSession, toApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { useNotificationText } from "@/lib/notificationText";
import { safeNext } from "@/lib/safeNext";
import type { NotificationList } from "@/lib/types";
import { useDismiss } from "@/lib/useDismiss";
import { usePoll } from "@/lib/usePoll";
import { CountBadge } from "./CountBadge";

const POLL_MS = 15_000;

export function NotificationBell() {
  const t = useTranslations("notifications");
  const text = useNotificationText();
  const f = useFormat();
  const [data, setData] = useState<NotificationList | null>(null);
  const [failed, setFailed] = useState(false);
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const pathname = usePathname();
  useDismiss(open, root, trigger, () => setOpen(false));

  const load = useCallback(async () => {
    try {
      setData(await api<NotificationList>("/notifications"));
      setFailed(false);
    } catch (err) {
      // Ada di setiap halaman, jadi sesi yang dicabut dari perangkat lain ketahuan di sini.
      if (toApiError(err).status === 401) setSession(null);
      setFailed(true); // Daftar terakhir tetap ditampilkan; polling berikutnya mencoba lagi.
    }
  }, []);
  // Membuka chat atau tiket menandai notifikasinya dibaca di backend, jadi angkanya dimuat ulang saat pindah halaman.
  usePoll(load, POLL_MS, pathname);

  async function markRead(path: string) {
    try {
      await api(path, { method: "PATCH" });
    } catch {
      // Dibiarkan: load di bawah menampilkan keadaan sebenarnya.
    }
    await load();
  }

  const unread = data?.unread_count ?? 0;
  return (
    // Tanpa "relative": popover mengikuti lebar navbar supaya tidak keluar layar di ponsel.
    <div ref={root}>
      <button
        ref={trigger}
        type="button"
        aria-expanded={open}
        aria-controls="notifikasi"
        aria-label={unread ? t("titleUnread", { count: unread }) : t("title")}
        onClick={() => {
          setOpen(!open);
          if (!open) void load();
        }}
        className="relative grid size-11 shrink-0 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
      >
        <Bell className="size-5" strokeWidth={1.5} aria-hidden />
        <CountBadge count={unread} />
      </button>
      {open && (
        // Solid: blur di dalam navbar yang sudah blur tidak dirender browser, jadi teks di belakangnya akan tembus.
        <section
          id="notifikasi"
          aria-label={t("title")}
          className="glass-panel absolute top-full end-0 mt-3 flex max-h-[min(32rem,calc(100dvh-8rem))] w-[min(24rem,100%)] flex-col bg-white p-2 transition-all duration-300 starting:-translate-y-2 starting:opacity-0 dark:bg-zinc-900"
        >
          <div className="flex min-h-12 items-center justify-between gap-3 pe-2 ps-4">
            <h2>{t("title")}</h2>
            {unread > 0 && (
              <button
                type="button"
                className="rounded-full px-3 py-2 text-sm font-semibold transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
                onClick={() => void markRead("/notifications/read-all")}
              >
                {t("markAll")}
              </button>
            )}
          </div>
          {failed && !data && <p className="px-4 pb-4">{t("failed")}</p>}
          {data?.notifications.length === 0 && <p className="px-4 pb-4 text-zinc-500 dark:text-zinc-400">{t("empty")}</p>}
          <ul className="overflow-y-auto">
            {data?.notifications.map((n) => ({ ...n, ...text(n) })).map((n) => (
              <li key={n.id}>
                <Link
                  href={safeNext(n.link_url) ?? "/"}
                  onClick={() => {
                    setOpen(false);
                    if (!n.is_read) void markRead(`/notifications/${n.id}/read`);
                  }}
                  className="grid grid-cols-[1fr_auto] gap-x-3 rounded-2xl px-4 py-3 transition-all duration-300 hover:bg-zinc-900/[0.06] dark:hover:bg-white/10"
                >
                  <span className={n.is_read ? "" : "font-semibold"}>{n.title}</span>
                  <time dateTime={n.created_at} className="flex items-center gap-2 text-sm text-zinc-500 dark:text-zinc-400">
                    {f.shortTime(n.created_at)}
                    {!n.is_read && (
                      <span className="size-2 rounded-full bg-brand">
                        <span className="sr-only">{t("unread")}</span>
                      </span>
                    )}
                  </time>
                  <span className="col-span-2 line-clamp-2 text-sm wrap-anywhere text-zinc-600 dark:text-zinc-300">{n.body}</span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
