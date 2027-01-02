"use client";

import { submitKeeping } from "@/lib/submitKeeping";
import { ExternalLink } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { Avatar } from "@/components/Avatar";
import { FormError } from "@/components/FormError";
import { Pills } from "@/components/Pills";
import { api, toApiError, type ApiError } from "@/lib/api";
import type { GroupMessage, GroupThread, Membership } from "@/lib/community";

/** Grup inbox komunitas: pengumuman, obrolan, dan (untuk leader) permintaan bergabung. */
export function GroupInbox({ slug }: { slug: string }) {
  const t = useTranslations("community");
  const locale = useLocale();
  const [membership, setMembership] = useState<Membership | null>(null);
  const [threads, setThreads] = useState<GroupThread[] | null>(null);
  const [selected, setSelected] = useState("");
  const [messages, setMessages] = useState<GroupMessage[]>([]);
  const [error, setError] = useState<ApiError | null>(null);
  const fail = (err: unknown) => setError(toApiError(err));

  useEffect(() => {
    const path = `/communities/${encodeURIComponent(slug)}`;
    api<Membership>(`${path}/membership`)
      .then(async (m) => {
        // Dipasang dulu: link Discord/Slack tetap ada walau inbox sedang mati.
        setMembership(m);
        const list = await api<GroupThread[]>(`/inbox/communities/${m.community_id}/threads`);
        setThreads(list);
        setSelected((list.find((x) => x.type === "GROUP_CHAT") ?? list[0])?.id ?? "");
      })
      .catch(fail);
  }, [slug]);

  const load = useCallback(async () => {
    if (selected) setMessages(await api<GroupMessage[]>(`/inbox/threads/${selected}/messages`));
  }, [selected]);

  useEffect(() => {
    setMessages([]);
    load().catch(fail);
    // Pesan baru diambil berkala selama halamannya terbuka.
    const timer = setInterval(() => document.visibilityState === "visible" && void load().catch(() => undefined), 15_000);
    return () => clearInterval(timer);
  }, [load]);

  const thread = threads?.find((x) => x.id === selected);
  const channel = membership && (membership.platform === "discord" || membership.platform === "slack") ? membership.invite_url : "";

  const send = async (form: FormData) => {
    try {
      await api(`/inbox/threads/${selected}/messages`, { method: "POST", body: { body: String(form.get("body")) } });
      setError(null);
      await load();
      return true;
    } catch (err) {
      fail(err);
      return false;
    }
  };

  return (
    <div className="grid grid-cols-1 gap-4">
      {channel && (
        <a href={channel} target="_blank" rel="noopener noreferrer nofollow" className="btn min-h-12 justify-center gap-2">
          {t(`join-${membership!.platform!}`)}
          <ExternalLink className="size-4 rtl:-scale-x-100" strokeWidth={1.75} aria-hidden />
        </a>
      )}
      <FormError error={error} />
      {!threads && !error && <p role="status">{t("loading")}</p>}
      {threads && <Pills label={t("inboxTitle")} items={threads.map((x) => ({ value: x.id, label: t(`thread-${x.type}`) }))} value={selected} onChange={setSelected} />}
      {thread && (
        <section className="glass-panel grid grid-cols-1 gap-4 p-5" aria-label={t(`thread-${thread.type}`)}>
          {messages.length === 0 && <p className="text-sm text-zinc-500 dark:text-zinc-400">{t("noMessages")}</p>}
          <ul className="grid max-h-[55dvh] grid-cols-1 gap-4 overflow-y-auto">
            {messages.map((m) => (
              <li key={m.id} className="flex items-start gap-3">
                <Avatar name={m.sender_name} url={m.avatar_url} />
                <div className="min-w-0">
                  <p className="flex flex-wrap items-baseline gap-x-2">
                    <span dir="auto" className="font-semibold">
                      {m.sender_name}
                    </span>
                    <time dateTime={m.created_at} className="text-xs text-zinc-500 dark:text-zinc-400">
                      {new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }).format(new Date(m.created_at))}
                    </time>
                  </p>
                  <p dir="auto" className="whitespace-pre-line wrap-anywhere">
                    {m.body}
                  </p>
                </div>
              </li>
            ))}
          </ul>
          {thread.can_post ? (
            <form onSubmit={submitKeeping(send)} className="flex items-end gap-2">
              <textarea name="body" required rows={2} maxLength={2000} aria-label={t("message")} placeholder={t("message")} className="glass-input min-w-0 flex-1" />
              <button className="btn min-h-11">{t("sendMessage")}</button>
            </form>
          ) : (
            <p className="text-sm text-zinc-500 dark:text-zinc-400">{t("readOnly")}</p>
          )}
        </section>
      )}
    </div>
  );
}
