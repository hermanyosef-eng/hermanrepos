"use client";
/** Komunitas yang dibawa dari panel leader lewat ?community=. */
const asked = () => new URLSearchParams(window.location.search).get("community") ?? "";

import { useConfirm } from "@/lib/useConfirm";
import { leads, type MyCommunity } from "@/lib/community";
import { parsePoint, POINT_PATTERN } from "@/lib/point";
import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { TicketScanner } from "@/components/TicketScanner";
import { api, toApiError, type ApiError } from "@/lib/api";
import { dayLabel } from "@/lib/eventDates";
import { download } from "@/lib/download";
import { checkMedia } from "@/lib/upload";
import { toWebp } from "@/lib/toWebp";
import type { ManagedEvent, Media, Room, ScanResult, Space } from "@/lib/types";
import { useSession } from "@/lib/useSession";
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

interface TicketDraft {
  key: number;
  name: string;
  price: string;
  quota: string;
  day: string;
}

interface SessionDraft {
  key: number;
  name: string;
  day: string;
  start: string;
  end: string;
  capacity: string;
}

/** Tanggal-tanggal acara kalau lebih dari sehari. */
function dayList(start: string, end: string): string[] {
  const out: string[] = [];
  for (let d = Date.parse(start.slice(0, 10)); d <= Date.parse(end.slice(0, 10)) && out.length < 15; d += 86_400_000) out.push(new Date(d).toISOString().slice(0, 10));
  return out;
}

/** Buat dan pantau event. Admin juga menyetujui, menolak, dan menyematkan. */
export function EventManager({ admin }: { admin: boolean }) {
  const t = useTranslations("eventAdmin");
  const locale = useLocale();
  const base = admin ? "/admin/events" : "/owner/events";
  const [list, setList] = useState<ManagedEvent[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [busy, setBusy] = useState(false);
  const [commission, setCommission] = useState<number | null>(null);
  const superadmin = useSession()?.user.role === "superadmin";
  useEffect(() => {
    api<{ commission_pct: number }>(`${base}/terms`)
      .then((terms) => setCommission(typeof terms?.commission_pct === "number" ? terms.commission_pct : null))
      .catch(() => undefined);
  }, [base]);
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
  const { ask, dialog } = useConfirm();

  return (
    <div className="grid gap-4">
      <p>{t(admin ? "introAdmin" : "intro")}</p>
      {dialog}
      <FormError error={error} />
      {commission !== null && (
        <section aria-label={t("commissionTitle")} className="glass-panel grid gap-2 p-5">
          <p className="font-semibold">{t("commission", { percent: commission })}</p>
          {admin && superadmin && (
            <form
              className="flex flex-wrap items-end gap-2"
              onSubmit={(ev) => {
                ev.preventDefault();
                const percent = Number(new FormData(ev.currentTarget).get("percent"));
                void run(async () => {
                  await api(`${base}/commission`, { method: "PUT", body: { percent } });
                  setCommission(percent);
                });
              }}
            >
              <label className="field">
                {t("percent")}
                <input key={commission} name="percent" type="number" min={0} max={100} defaultValue={commission} required className="glass-input w-28" />
              </label>
              <button className={quiet} disabled={busy}>
                {t("save")}
              </button>
            </form>
          )}
        </section>
      )}
      {list?.some((e) => e.status === "PUBLISHED" && !!e.tickets?.length) && (
        <TicketScanner scan={(token) => api<ScanResult>(`${base}/scan`, { method: "POST", body: { token } })} />
      )}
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
              <span className="block text-sm">{t("commission", { percent: e.commission_pct })}</span>
              {e.tickets?.map((x) => (
                <span key={x.id} className="block text-sm">
                  {t("sold", { name: x.name, sold: x.sold, quota: x.quota })}
                </span>
              ))}
              {e.sessions?.map((x) => (
                <span key={x.id} className="block text-sm">
                  {t("sold", { name: `${x.name} (${dayLabel(x.day, locale)}, ${x.start}–${x.end})`, sold: x.sold, quota: x.capacity })}
                </span>
              ))}
              {!admin && !!e.tickets?.length && e.status === "PUBLISHED" && <span className="block text-sm">{t("payoutNote")}</span>}
            </p>
            {!!e.documents?.length && (
              <div className="flex flex-wrap gap-2">
                {e.documents.map((d) => (
                  <button key={d.file} type="button" dir="auto" className={`${quiet} max-w-full wrap-anywhere`} onClick={() => void download(`${base}/${e.id}/documents/${d.file}`, d.name).catch((err: unknown) => setError(toApiError(err)))}>
                    {d.name}
                  </button>
                ))}
              </div>
            )}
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
              {!admin && e.status !== "PUBLISHED" && e.status !== "CANCELLED" && (
                <button type="button" className={quiet} disabled={busy} onClick={() => ask(t("delete"), () => run(() => api(`${base}/${e.id}`, { method: "DELETE" })))}>
                  {t("delete")}
                </button>
              )}
            </div>
            {admin && e.status === "PUBLISHED" && (
              <details>
                <summary className="cursor-pointer font-semibold">{t("cancel")}</summary>
                <form
                  className="mt-2 grid gap-2"
                  onSubmit={(ev) => {
                    ev.preventDefault();
                    const reason = new FormData(ev.currentTarget).get("reason");
                    void run(() => api(`${base}/${e.id}/cancel`, { method: "POST", body: { reason } }));
                  }}
                >
                  <p className="text-sm">{t("cancelNote")}</p>
                  <label className="field">
                    {t("cancelReason")}
                    <input name="reason" required maxLength={500} dir="auto" className="glass-input" />
                  </label>
                  <button className={`${quiet} justify-self-start`} disabled={busy}>
                    {t("cancelConfirm")}
                  </button>
                </form>
              </details>
            )}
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
      <EventForm
        admin={admin}
        busy={busy}
        error={error}
        onSubmit={(event, files) =>
          run(() => {
            const body = new FormData();
            body.set("event", JSON.stringify(event));
            files.forEach((file) => body.append("documents", file));
            return api(base, { method: "POST", body });
          })
        }
      />
    </div>
  );
}

function EventForm({ admin, busy, error, onSubmit }: { admin: boolean; busy: boolean; error: ApiError | null; onSubmit: (event: Record<string, unknown>, files: File[]) => Promise<boolean> }) {
  const t = useTranslations("eventAdmin");
  const uploads = useUploads<Media>("/provider/media", { check: (file) => checkMedia(file, "image"), prepare: toWebp });
  const image = uploads.results[0]?.url ?? "";
  const uploading = uploads.items.some((i) => i.status !== "done" && i.status !== "error");
  const [spaces, setSpaces] = useState<Space[]>([]);
  const [documents, setDocuments] = useState<File[]>([]);
  const [spaceId, setSpaceId] = useState("");
  const [rooms, setRooms] = useState<Room[]>([]);
  const [communities, setCommunities] = useState<MyCommunity[]>([]);
  const [dates, setDates] = useState({ start: "", end: "" });
  const [tickets, setTickets] = useState<TicketDraft[]>([]);
  const [sessions, setSessions] = useState<SessionDraft[]>([]);
  const locale = useLocale();
  const days = dayList(dates.start, dates.end);
  const edit = (key: number, patch: Partial<TicketDraft>) => setTickets((list) => list.map((x) => (x.key === key ? { ...x, ...patch } : x)));

  // Acara sehari: dayList hanya berisi satu tanggal, dipakai langsung sebagai pilihan.
  const sessionDays = days.length > 0 ? days : dates.start ? [dates.start.slice(0, 10)] : [];
  const editSession = (key: number, patch: Partial<SessionDraft>) => setSessions((list) => list.map((x) => (x.key === key ? { ...x, ...patch } : x)));

  // Hanya space owner yang bisa mengunci ruangannya sendiri.
  useEffect(() => {
    if (admin) return;
    api<Space[]>("/provider/spaces")
      .then((data) => setSpaces(Array.isArray(data) ? data : []))
      .catch(() => undefined);
  }, [admin]);
  useEffect(() => {
    if (admin) return;
    api<MyCommunity[]>("/my-communities")
      .then((data) => setCommunities((Array.isArray(data) ? data : []).filter((c) => c.status === "APPROVED" && leads(c.role))))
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
    const fields = Object.fromEntries([...new FormData(target)].filter(([, value]) => typeof value === "string"));
    const body = {
      ...fields,
      ...parsePoint(String(fields.point ?? "")),
      point: undefined,
      image,
      tickets: tickets.map((x) => ({ name: x.name, price: Number(x.price), quota: Number(x.quota), day: days.includes(x.day) ? x.day : "" })),
      sessions:
        tickets.length > 0
          ? sessions.map((x) => ({ name: x.name, day: sessionDays.includes(x.day) ? x.day : (sessionDays[0] ?? ""), start: x.start, end: x.end, capacity: Number(x.capacity) }))
          : [],
    };
    if (await onSubmit(body, documents)) {
      setDocuments([]);
      target.reset();
      uploads.clear();
      setSpaceId("");
      setDates({ start: "", end: "" });
      setTickets([]);
      setSessions([]);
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
        <label className="field">
          {t("point")}
          <input name="point" pattern={POINT_PATTERN} placeholder="-6.9147, 107.6024" dir="ltr" className="glass-input min-w-0" />
        </label>
        {communities.length > 0 && (
          <label className="field">
            {t("community")}
            <select name="community_id" key={communities.length} defaultValue={asked()} className="glass-input">
              <option value="">{t("noCommunity")}</option>
              {communities.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </label>
        )}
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
          <input name="start" type="datetime-local" required className="glass-input min-w-0" onChange={(e) => setDates((d) => ({ ...d, start: e.target.value }))} />
        </label>
        <label className="field">
          {t("end")}
          <input name="end" type="datetime-local" required className="glass-input min-w-0" onChange={(e) => setDates((d) => ({ ...d, end: e.target.value }))} />
        </label>
        <fieldset className="grid gap-3 sm:col-span-2">
          <legend className="field-label mb-1.5">{t("tickets")}</legend>
          {tickets.map((x, i) => (
            <div key={x.key} role="group" aria-label={t("ticketNo", { n: i + 1 })} className="grid gap-2 sm:grid-cols-[2fr_1fr_1fr_1fr_auto] sm:items-end">
              <label className="field">
                {t("ticketName")}
                <input value={x.name} onChange={(e) => edit(x.key, { name: e.target.value })} required maxLength={60} dir="auto" className="glass-input min-w-0" />
              </label>
              <label className="field">
                {t("ticketPrice")}
                <input type="number" min={0} value={x.price} onChange={(e) => edit(x.key, { price: e.target.value })} required className="glass-input min-w-0" />
              </label>
              <label className="field">
                {t("ticketQuota")}
                <input type="number" min={1} value={x.quota} onChange={(e) => edit(x.key, { quota: e.target.value })} required className="glass-input min-w-0" />
              </label>
              <label className="field">
                {t("ticketDay")}
                <select value={days.includes(x.day) ? x.day : ""} onChange={(e) => edit(x.key, { day: e.target.value })} className="glass-input min-w-0">
                  <option value="">{t("allDays")}</option>
                  {days.map((day) => (
                    <option key={day} value={day}>
                      {dayLabel(day, locale)}
                    </option>
                  ))}
                </select>
              </label>
              <button type="button" className="btn-quiet min-h-11 px-5" aria-label={t("removeTicket", { n: i + 1 })} onClick={() => setTickets((list) => list.filter((y) => y.key !== x.key))}>
                {t("delete")}
              </button>
            </div>
          ))}
          {tickets.length < 10 && (
            <button type="button" className="btn-quiet min-h-11 px-5 justify-self-start" onClick={() => setTickets((list) => [...list, { key: Date.now(), name: "", price: "", quota: "", day: "" }])}>
              {t("addTicket")}
            </button>
          )}
        </fieldset>
        {tickets.length > 0 && (
          <fieldset className="grid gap-3 sm:col-span-2">
            <legend className="field-label mb-1.5">{t("sessions")}</legend>
            <p className="field-hint">{t("sessionHint")}</p>
            {sessions.map((x, i) => (
              <div key={x.key} role="group" aria-label={t("sessionNo", { n: i + 1 })} className="grid gap-2 sm:grid-cols-[2fr_1.5fr_1fr_1fr_1fr_auto] sm:items-end">
                <label className="field">
                  {t("sessionName")}
                  <input value={x.name} onChange={(e) => editSession(x.key, { name: e.target.value })} maxLength={60} placeholder={t("sessionNo", { n: i + 1 })} dir="auto" className="glass-input min-w-0" />
                </label>
                <label className="field">
                  {t("sessionDay")}
                  <select value={sessionDays.includes(x.day) ? x.day : (sessionDays[0] ?? "")} onChange={(e) => editSession(x.key, { day: e.target.value })} required className="glass-input min-w-0">
                    {sessionDays.map((day) => (
                      <option key={day} value={day}>
                        {dayLabel(day, locale)}
                      </option>
                    ))}
                  </select>
                </label>
                <label className="field">
                  {t("sessionStart")}
                  <input type="time" value={x.start} onChange={(e) => editSession(x.key, { start: e.target.value })} required className="glass-input min-w-0" />
                </label>
                <label className="field">
                  {t("sessionEnd")}
                  <input type="time" value={x.end} onChange={(e) => editSession(x.key, { end: e.target.value })} required className="glass-input min-w-0" />
                </label>
                <label className="field">
                  {t("capacity")}
                  <input type="number" min={1} max={100000} value={x.capacity} onChange={(e) => editSession(x.key, { capacity: e.target.value })} required className="glass-input min-w-0" />
                </label>
                <button type="button" className="btn-quiet min-h-11 px-5" aria-label={t("removeSession", { n: i + 1 })} onClick={() => setSessions((list) => list.filter((y) => y.key !== x.key))}>
                  {t("delete")}
                </button>
              </div>
            ))}
            {sessions.length < 50 && (
              <button
                type="button"
                className="btn-quiet min-h-11 px-5 justify-self-start"
                // Sesi berikutnya menyalin tanggal dan kuota sesi sebelumnya.
                onClick={() => setSessions((list) => [...list, { key: Date.now(), name: "", day: list.at(-1)?.day ?? "", start: "", end: "", capacity: list.at(-1)?.capacity ?? "" }])}
              >
                {t("addSession")}
              </button>
            )}
          </fieldset>
        )}
        {tickets.length > 0 && (
          <>
            <label className="field">
              {t("salesStart")}
              <input name="sales_start" type="datetime-local" className="glass-input min-w-0" />
            </label>
            <label className="field">
              {t("salesEnd")}
              <input name="sales_end" type="datetime-local" max={dates.end || undefined} className="glass-input min-w-0" />
            </label>
          </>
        )}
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
        <label className="field sm:col-span-2">
          {t(admin ? "documentsOptional" : "documents")}
          <input
            type="file"
            multiple
            required={!admin}
            accept="application/pdf,image/jpeg,image/png"
            className="glass-input min-w-0"
            onChange={(e) => setDocuments(Array.from(e.target.files ?? []))}
          />
        </label>
        <p className="text-sm sm:col-span-2">{t("documentsHint")}</p>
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
