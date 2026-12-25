"use client";

import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { Avatar } from "@/components/Avatar";
import { FormError } from "@/components/FormError";
import { PANE_ITEM, SplitPane } from "@/components/SplitPane";
import { Thread } from "@/components/Thread";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { useFormat } from "@/lib/format";
import type { ChatMessage, ConversationView, MessagePage, Session } from "@/lib/types";
import { announceUnread, countUnread } from "@/lib/unread";
import { usePoll } from "@/lib/usePoll";
import { useSession } from "@/lib/useSession";

const LIST_POLL_MS = 6_000;
const CHAT_POLL_MS = 4_000;

export function Messages() {
  const t = useTranslations("messages");
  const session = useSession();
  const selected = useSearchParams().get("c");
  if (session === undefined) return null;
  return (
    <div className="grid gap-5 py-4">
      <h1>{t("title")}</h1>
      {session ? (
        <Inbox session={session} selected={selected} />
      ) : (
        <Link href={`/auth?next=${encodeURIComponent(selected ? `/messages?c=${selected}` : "/messages")}`} className="btn justify-self-start">
          {t("signIn")}
        </Link>
      )}
    </div>
  );
}

function Inbox({ session, selected }: { session: Session; selected: string | null }) {
  const t = useTranslations("messages");
  const f = useFormat();
  const token = session.access_token;
  const [list, setList] = useState<ConversationView[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);

  const load = useCallback(async () => {
    try {
      setList(await api<ConversationView[]>("/conversations", { token }));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [token]);
  usePoll(load, LIST_POLL_MS);

  useEffect(() => {
    if (list) announceUnread(countUnread(list, selected));
  }, [list, selected]);

  const current = list?.find((c) => c.id === selected);
  return (
    <>
      <FormError error={error} />
      <SplitPane
        showDetail={!!selected}
        list={
          <>
            {list === null && !error && <p className="p-4">{t("loadingList")}</p>}
            {list?.length === 0 && (
              <p className="p-4 text-zinc-500 dark:text-zinc-400">
                {session.user.role === "customer"
                  ? t("emptyCustomer")
                  : t("emptyOwner")}
              </p>
            )}
            <ul aria-label={t("list")} className="grid grid-cols-1 gap-1">
              {list?.map((c) => (
                <li key={c.id}>
                  <Link href={`/messages?c=${c.id}`} aria-current={c.id === selected} className={PANE_ITEM}>
                    <span className="flex items-center gap-3">
                      <Avatar name={c.other_name} url={c.other_avatar_url} size="md" />
                      <span className="grid min-w-0 flex-1 gap-1">
                        <span className="flex items-baseline justify-between gap-3">
                          <span className="truncate font-semibold">{c.other_name}</span>
                          {c.last_message_at && <time className="shrink-0 text-xs text-zinc-500 dark:text-zinc-400" dateTime={c.last_message_at}>{f.shortTime(c.last_message_at)}</time>}
                        </span>
                        <span className="truncate text-sm text-zinc-500 dark:text-zinc-400">{c.space_title}</span>
                        <span className="flex items-center justify-between gap-3 text-sm">
                          <span className={`truncate ${c.unread_count && c.id !== selected ? "font-semibold" : ""}`}>{c.last_message || t("noMessage")}</span>
                          {c.unread_count > 0 && c.id !== selected && (
                            <span className="shrink-0 rounded-full bg-danger px-2 text-white" aria-label={t("unread", { count: c.unread_count })}>
                              {c.unread_count}
                            </span>
                          )}
                        </span>
                      </span>
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </>
        }
        detail={
          selected ? (
            <Chat key={selected} id={selected} info={current} me={session.user.id} token={token} onChanged={load} />
          ) : (
            <p className="m-auto p-6 text-zinc-500 dark:text-zinc-400">{t("pick")}</p>
          )
        }
      />
    </>
  );
}

interface ChatProps {
  id: string;
  info?: ConversationView;
  me: string;
  token: string;
  onChanged: () => Promise<void>;
}

function Chat({ id, info, me, token, onChanged }: ChatProps) {
  const t = useTranslations("messages");
  const [messages, setMessages] = useState<ChatMessage[] | null>(null);
  const [hasMore, setHasMore] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  // Terpisah dari error, supaya polling yang berhasil tidak menghapus pesan gagal kirim.
  const [sendError, setSendError] = useState<ApiError | null>(null);
  const loaded = useRef(false);
  const path = `/conversations/${id}/messages`;

  const load = useCallback(async () => {
    try {
      const page = await api<MessagePage>(path, { token });
      // Halaman pertama yang menentukan apakah masih ada pesan lama; polling berikutnya hanya menambah.
      if (!loaded.current) setHasMore(page.has_more);
      loaded.current = true;
      setMessages((prev) => {
        const fresh = new Set(page.messages.map((m) => m.id));
        return [...(prev ?? []).filter((m) => !fresh.has(m.id)), ...page.messages];
      });
      setError(null);
    } catch (err) {
      setError(toApiError(err));
    }
  }, [path, token]);
  usePoll(load, CHAT_POLL_MS);

  async function older() {
    const first = messages?.[0];
    if (!first) return;
    try {
      const page = await api<MessagePage>(`${path}?before=${first.id}`, { token });
      setMessages((prev) => [...page.messages, ...(prev ?? [])]);
      setHasMore(page.has_more);
    } catch (err) {
      setError(toApiError(err));
    }
  }

  async function send(body: string) {
    try {
      await api(path, { method: "POST", token, body: { body } });
      setSendError(null);
    } catch (err) {
      setSendError(toApiError(err));
      return false;
    }
    await Promise.all([load(), onChanged()]);
    return true;
  }

  return (
    <Thread
      header={
        <div className="flex items-center gap-3">
          <Link href="/messages" aria-label={t("back")} className="grid size-11 shrink-0 place-items-center rounded-full hover:bg-zinc-900/[0.07] lg:hidden dark:hover:bg-white/10">
            <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
          </Link>
          {info && (
            <>
              <Avatar name={info.other_name} url={info.other_avatar_url} />
              <div className="min-w-0">
                <h2 className="truncate">{info.other_name}</h2>
                <Link href={`/spaces/${info.space_slug}`} className="block truncate text-sm text-zinc-500 underline-offset-4 hover:underline dark:text-zinc-400">
                  {info.space_title}
                </Link>
              </div>
            </>
          )}
        </div>
      }
      bubbles={messages?.map((m) => ({ id: m.id, mine: m.sender_id === me, body: m.body, created_at: m.created_at })) ?? null}
      onOlder={hasMore ? () => void older() : undefined}
      error={sendError ?? error}
      closed={error?.status === 404 ? t("notFound") : info?.other_active === false ? t("otherInactive") : undefined}
      onSend={send}
    />
  );
}
