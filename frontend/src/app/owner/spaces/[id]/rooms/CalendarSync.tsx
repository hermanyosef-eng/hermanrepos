"use client";

import { CalendarSync as SyncIcon } from "lucide-react";
import { useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, baseURL } from "@/lib/api";
import type { Room } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";

/** URL iCal pribadi satu room, untuk ditempel ke Google Calendar atau Apple Calendar. */
export function CalendarSync({ room }: { room: Room }) {
  const t = useTranslations("calendar");
  const common = useTranslations("common");
  const [url, setUrl] = useState("");
  const [status, setStatus] = useState("");
  const { error, busy, run } = useSubmit(setStatus);

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      return t("copied");
    } catch {
      return t("copyManually"); // Browser menolak akses clipboard; URL-nya tetap bisa disalin dari kotak.
    }
  }
  const load = (rotate: boolean) =>
    void run(async () => {
      const { token } = await api<{ token: string }>(`/rooms/${room.id}/calendar-token`, { method: "POST", body: { rotate } });
      const next = new URL(`${baseURL}/rooms/${room.id}/calendar.ics?token=${token}`, window.location.origin).href;
      setUrl(next);
      const copied = await copy(next);
      return rotate ? `${t("rotated")} ${copied}` : copied;
    });

  return (
    <>
      <button type="button" className="btn-quiet gap-2" disabled={busy} aria-label={t("copyAria", { name: room.name })} onClick={() => load(false)}>
        <SyncIcon className="size-4.5" strokeWidth={1.75} aria-hidden />
        {t("copy")}
      </button>
      {!url && <FormError error={error} />}
      {url && (
        <Modal title={t("title", { name: room.name })} onClose={() => setUrl("")}>
          <label className="field">
            {t("url")}
            <input readOnly value={url} dir="ltr" onFocus={(e) => e.target.select()} className="glass-input" />
          </label>
          <p role="status" className="font-semibold">
            {status}
          </p>
          <ul className="grid gap-2">
            <li>{t("google")}</li>
            <li>{t("apple")}</li>
          </ul>
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t("private")}</p>
          <FormError error={error} />
          <div className="flex flex-wrap gap-3">
            <button type="button" className="btn" disabled={busy} onClick={() => void run(() => copy(url))}>
              {t("copyAgain")}
            </button>
            <button type="button" className="btn-quiet px-6" disabled={busy} onClick={() => load(true)}>
              {t("rotate")}
            </button>
            <button type="button" className="btn-quiet px-6" onClick={() => setUrl("")}>
              {common("close")}
            </button>
          </div>
        </Modal>
      )}
    </>
  );
}
