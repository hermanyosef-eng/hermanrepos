"use client";

import { SendHorizontal } from "lucide-react";
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { ApiError } from "@/lib/api";
import { FormError } from "./FormError";

export interface Bubble {
  id: string;
  mine: boolean;
  /** Nama pengirim, jika lawan bicaranya bisa lebih dari satu orang. */
  name?: string;
  body: string;
  created_at: string;
}

interface Props {
  header: ReactNode;
  bubbles: Bubble[] | null;
  /** Ada jika masih ada pesan yang lebih lama. */
  onOlder?: () => void;
  error: ApiError | null;
  /** Pengganti kolom tulis, misalnya saat tiket sudah ditutup. */
  closed?: string;
  onSend: (body: string) => Promise<boolean>;
}

/** Isi percakapan dan kolom balas. Dipakai chat dan tiket bantuan. */
export function Thread({ header, bubbles, onOlder, error, closed, onSend }: Props) {
  const t = useTranslations("messages");
  const f = useFormat();
  const scroller = useRef<HTMLDivElement>(null);
  const last = bubbles?.at(-1)?.id;
  useEffect(() => {
    const el = scroller.current;
    if (el && last) el.scrollTop = el.scrollHeight;
  }, [last]);

  return (
    <>
      <div className="border-b border-zinc-900/10 px-4 py-3 sm:px-6 dark:border-white/10">{header}</div>
      <div ref={scroller} role="log" aria-label={t("log")} tabIndex={0} className="flex-1 overflow-y-auto px-4 py-4 -outline-offset-4 sm:px-6">
        {bubbles === null && !error && <p>{t("loading")}</p>}
        {bubbles?.length === 0 && <p className="text-zinc-500 dark:text-zinc-400">{t("empty")}</p>}
        {onOlder && (
          <button type="button" className="btn-quiet mx-auto mb-4 flex text-sm" onClick={onOlder}>
            {t("older")}
          </button>
        )}
        <ul className="grid gap-3">
          {bubbles?.map((b) => (
            <li key={b.id} className={`grid max-w-[85%] gap-1 sm:max-w-[70%] ${b.mine ? "justify-self-end" : "justify-self-start"}`}>
              <p
                dir="auto"
                className={`w-fit rounded-2xl px-4 py-2.5 whitespace-pre-wrap wrap-anywhere ${
                  b.mine ? "justify-self-end bg-brand text-on-brand" : "bg-zinc-900/[0.07] dark:bg-white/10"
                }`}
              >
                {b.body}
              </p>
              <p className={`px-1 text-xs text-zinc-500 dark:text-zinc-400 ${b.mine ? "text-end" : ""}`}>
                {b.name && `${b.name}, `}
                <time dateTime={b.created_at}>{f.shortTime(b.created_at)}</time>
              </p>
            </li>
          ))}
        </ul>
      </div>
      <div className="grid gap-3 border-t border-zinc-900/10 p-3 dark:border-white/10">
        <FormError error={error} />
        {closed ? <p className="px-3 py-2">{closed}</p> : <Composer onSend={onSend} />}
      </div>
    </>
  );
}

function Composer({ onSend }: { onSend: Props["onSend"] }) {
  const t = useTranslations("messages");
  const [body, setBody] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e?: FormEvent) {
    e?.preventDefault();
    if (busy || !body.trim()) return;
    setBusy(true);
    // Isian hanya dikosongkan kalau benar-benar terkirim.
    if (await onSend(body)) setBody("");
    setBusy(false);
  }

  return (
    <form onSubmit={submit} className="flex items-end gap-2">
      <textarea
        aria-label={t("write")}
        placeholder={t("write")}
        value={body}
        maxLength={2000}
        rows={1}
        onChange={(e) => setBody(e.target.value)}
        onKeyDown={(e) => {
          if (e.key !== "Enter" || e.shiftKey || e.nativeEvent.isComposing) return;
          e.preventDefault();
          void submit();
        }}
        className="glass-input field-sizing-content max-h-40 min-h-12 resize-none"
      />
      <button aria-label={t("send")} disabled={busy || !body.trim()} className="btn size-12 shrink-0 p-0">
        <SendHorizontal className="size-5 rtl:-scale-x-100" strokeWidth={1.75} aria-hidden />
      </button>
    </form>
  );
}
