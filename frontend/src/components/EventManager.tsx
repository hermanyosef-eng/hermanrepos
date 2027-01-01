"use client";

import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { api, toApiError, type ApiError } from "@/lib/api";
import { checkMedia } from "@/lib/upload";
import { toWebp } from "@/lib/toWebp";
import type { ManagedEvent, Media, Room, Space } from "@/lib/types";
import { useUploads } from "@/lib/useUploads";

const ZONES = [
  ["Asia/Jakarta", "WIB"],
  ["Asia/Makassar", "WITA"],
  ["Asia/Jayapura", "WIT"],
  ["Asia/Kuala_Lumpur", "MYT"],
  ["Asia/Singapore", "SGT"],
  ["Asia/Tokyo", "JST"],
  ["Australia/Sydney", "AEDT"],
] as const;

/** Buat dan pantau event. Admin juga menyetujui, menolak, dan menyematkan. */
export function EventManager({ admin }: { admin: boolean }) {
  const t = useTranslations("eventAdmin");
  const locale = useLocale();
  const base = admin ? "/admin/events" : "/owner/events";
  const [list, setList] = useState<ManagedEvent[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => {
    const data = await api<ManagedEvent[]>(base);
    setList(Array.isArray(data) ? data : []);
  }, [base]);
  useEffect(() => {
    load().catch((err: unknown) => setError(toApiError(err)));
  }, [load]);

  async function run(work: () => Promise<unknown>) {
    setBusy(true);
    setError(null);
    try {
      await work();
      await load();
      return true;
    } catch (err) {
      setError(toApiError(err));
      return false;
    } finally {
      setBusy(false);
    }
  }
  const when = (e: ManagedEvent) =>
    new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short", timeZone: "UTC" }).formatRange(new Date(`${e.start}:00Z`), new Date(`${e.end}:00Z`));
  const quiet = "btn-quiet min-h-11 px-5";

  return (
    <div className="grid gap-4">
      <p>{t(admin ? "introAdmin" : "intro")}</p>
      <FormError error={error} />
      <ul className="grid gap-3">
        {list?.map((e) => (
          <li key={e.id} className="glass-panel grid gap-2 p-5">
            <p className="min-w-0 wrap-anywhere">
              <span dir="auto" className="block font-semibold">
                {e.title}
              </span>
              <span className="block text-sm">
                {when(e)} · {[e.space_name || e.venue, e.city].join(", ")}
              </span>
              <span className="block text-sm font-semibold">{t(`status-${e.status}`)}</span>
              {e.reject_note && <span className="block text-sm">{e.reject_note}</span>}
            </p>
            {admin && e.status === "PENDING" && (
              <p dir="auto" className="text-sm whitespace-pre-line wrap-anywhere">
                {e.description}
              </p>
            )}
            <div className="flex flex-wrap gap-2">
              {e.status === "PUBLISHED" && (
                <Link href={`/events/${e.slug}`} className={quiet}>
                  {t("view")}
                </Link>
              )}
              {admin && e.status === "PUBLISHED" && (
                <button type="button" className={quiet} disabled={busy} onClick={() => void run(() => api(`${base}/${e.id}/pin`, { method: "PUT", body: { pinned: !e.pinned } }))}>
                  {t(e.pinned ? "unpin" : "pin")}
                </button>
              )}
              {admin && e.status === "PENDING" && (
                <button type="button" className="btn min-h-11 px-5" disabled={busy} onClick={() => void run(() => api(`${base}/${e.id}/approve`, { method: "POST", body: {} }))}>
                  {t("approve")}
                </button>
              )}
              {!admin && e.status !== "PUBLISHED" && (
                <button type="button" className={quiet} disabled={busy} onClick={() => void run(() => api(`${base}/${e.id}`, { method: "DELETE" }))}>
                  {t("delete")}
                </button>
              )}
            </div>
            {admin && e.status === "PENDING" && (
              <form
                className="flex flex-wrap items-end gap-2"
                onSubmit={(ev) => {
                  ev.preventDefault();
                  const reason = new FormData(ev.currentTarget).get("reason");
                  void run(() => api(`${base}/${e.id}/reject`, { method: "POST", body: { reason } }));
                }}
              >
                <label className="field min-w-0 grow">
                  {t("reason")}
                  <input name="reason" required maxLength={500} dir="auto" className="glass-input" />
                </label>
                <button className={quiet} disabled={busy}>
                  {t("reject")}
                </button>
              </form>
            )}
          </li>
        ))}
      </ul>
      {list?.length === 0 && <p className="glass-panel p-6">{t("empty")}</p>}
      <EventForm admin={admin} busy={busy} error={error} onSubmit={(body) => run(() => api(base, { method: "POST", body }))} />
    </div>
  );
}

function EventForm({ admin, busy, error, onSubmit }: { admin: boolean; busy: boolean; error: ApiError | null; onSubmit: (body: Record<string, unknown>) => Promise<boolean> }) {
  const t = useTranslations("eventAdmin");
  const uploads = useUploads<Media>("/provider/media", { check: (file) => checkMedia(file, "image"), prepare: toWebp });
  const image = uploads.results[0]?.url ?? "";
  const uploading = uploads.items.some((i) => i.status !== "done" && i.status !== "error");
  const [spaces, setSpaces] = useState<Space[]>([]);
  const [spaceId, setSpaceId] = useState("");
  const [rooms, setRooms] = useState<Room[]>([]);

  // Hanya space owner yang bisa mengunci ruangannya sendiri.
  useEffect(() => {
    if (admin) return;
    api<Space[]>("/provider/spaces")
      .then((data) => setSpaces(Array.isArray(data) ? data : []))
      .catch(() => undefined);
  }, [admin]);
  useEffect(() => {
    setRooms([]);
    if (!spaceId) return;
    api<Room[]>(`/provider/spaces/${spaceId}/rooms`)
      .then((data) => setRooms((Array.isArray(data) ? data : []).filter((r) => r.is_active)))
      .catch(() => undefined);
  }, [spaceId]);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const target = e.currentTarget;
    const body = { ...Object.fromEntries(new FormData(target)), image };
    if (await onSubmit(body)) {
      target.reset();
      uploads.clear();
      setSpaceId("");
    }
  }

  const text = (name: string, label: string, min: number, max: number, required = true) => (
    <label className="field">
      {label}
      <input name={name} required={required} minLength={min} maxLength={max} dir="auto" className="glass-input min-w-0" />
    </label>
  );

  return (
    <section className="glass-panel grid gap-4 p-6" aria-labelledby="new-event">
      <h2 id="new-event" className="text-lg font-semibold">
        {t("create")}
      </h2>
      <form onSubmit={(e) => void submit(e)} className="grid gap-3 sm:grid-cols-2">
        {text("title", t("title"), 5, 120)}
        {text("city", t("city"), 2, 80)}
        {!admin && (
          <>
            <label className="field">
              {t("space")}
              <select name="space_id" value={spaceId} onChange={(e) => setSpaceId(e.target.value)} className="glass-input">
                <option value="">{t("outside")}</option>
                {spaces.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.title}
                  </option>
                ))}
              </select>
            </label>
            {spaceId && (
              <label className="field">
                {t("room")}
                <select name="room_id" className="glass-input">
                  {rooms.map((r) => (
                    <option key={r.id} value={r.id}>
                      {r.name}
                    </option>
                  ))}
                </select>
              </label>
            )}
          </>
        )}
        {text("venue", t(spaceId ? "venueRoom" : "venue"), 5, 200, !spaceId)}
        {!spaceId && (
          <label className="field">
            {t("timezone")}
            <select name="timezone" className="glass-input">
              {ZONES.map(([id, label]) => (
                <option key={id} value={id}>
                  {label}
                </option>
              ))}
            </select>
          </label>
        )}
        <label className="field">
          {t("start")}
          <input name="start" type="datetime-local" required className="glass-input min-w-0" />
        </label>
        <label className="field">
          {t("end")}
          <input name="end" type="datetime-local" required className="glass-input min-w-0" />
        </label>
        <label className="field sm:col-span-2">
          {t("description")}
          <textarea name="description" required minLength={20} maxLength={5000} rows={6} dir="auto" className="glass-input" />
        </label>
        {text("youtube", t("video"), 11, 200, false)}
        <label className="field">
          {t("image")}
          <input
            type="file"
            accept="image/*"
            className="glass-input min-w-0"
            onChange={(e) => {
              uploads.clear();
              uploads.add(Array.from(e.target.files ?? []).slice(0, 1));
            }}
          />
        </label>
        {image && (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={image} alt="" className="h-40 w-full rounded-2xl object-cover sm:col-span-2" />
        )}
        <p className="text-sm font-semibold sm:col-span-2">{t("final")}</p>
        <div className="sm:col-span-2">
          <FormError error={uploads.items[0]?.error ?? error} />
        </div>
        <button className="btn sm:col-span-2 sm:justify-self-start" disabled={busy || uploading}>
          {t(admin ? "publish" : "submit")}
        </button>
      </form>
    </section>
  );
}
