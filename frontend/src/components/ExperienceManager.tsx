"use client";

import { parsePoint, POINT_PATTERN, pointText } from "@/lib/point";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { ConfirmModal } from "@/components/ConfirmModal";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { Success } from "@/components/Success";
import { api, type ApiError } from "@/lib/api";
import { leads, type MyCommunity } from "@/lib/community";
import { dayLabel } from "@/lib/eventDates";
import { EXPERIENCE_CATEGORIES, type Experience, type ItineraryStep } from "@/lib/experience";
import { useFormat } from "@/lib/format";
import { toWebp } from "@/lib/toWebp";
import type { Media, Space } from "@/lib/types";
import { checkMedia } from "@/lib/upload";
import { useAdminActions } from "@/lib/useAdminActions";
import { useUploads } from "@/lib/useUploads";

const lines = (text: string) => text.split("\n").map((s) => s.trim()).filter(Boolean);

/** Pengelolaan experience, dipakai host (space owner) dan admin. */
export function ExperienceManager({ admin }: { admin: boolean }) {
  const t = useTranslations("experienceAdmin");
  const x = useTranslations("experience");
  const f = useFormat();
  const base = admin ? "/admin" : "/host";
  const [list, setList] = useState<Experience[] | null>(null);
  // "new": formulir kosong; ID: experience yang sedang dibuka.
  const [open, setOpen] = useState("");
  const [current, setCurrent] = useState<Experience | null>(null);
  const [rejecting, setRejecting] = useState<Experience | null>(null);
  const load = useCallback(async () => {
    setList(await api<Experience[]>(`${base}/experiences`));
    setCurrent(open && open !== "new" ? await api<Experience>(`${base}/experiences/${open}`) : null);
  }, [base, open]);
  const { error, run } = useAdminActions(load);
  const act = (path: string, body?: unknown) => void run(() => api(`${base}/${path}`, { method: "POST", body }));

  return (
    <div className="grid grid-cols-1 gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="max-w-prose text-sm">{t(admin ? "introAdmin" : "introHost")}</p>
        <button type="button" className="btn min-h-11" onClick={() => setOpen(open === "new" ? "" : "new")}>
          {t(open === "new" ? "close" : "new")}
        </button>
      </div>
      <FormError error={error} />
      {!list && !error && <p role="status">{x("loading")}</p>}
      {list?.length === 0 && open !== "new" && <p className="glass-panel p-6">{t("empty")}</p>}
      {open === "new" && (
        <ExperienceForm
          admin={admin}
          onSave={async (body) => {
            let id = "";
            const ok = await run(async () => void (id = (await api<Experience>(`${base}/experiences`, { method: "POST", body })).id));
            if (ok) setOpen(id);
          }}
        />
      )}
      <ul className="grid gap-3">
        {list?.map((e) => (
          <li key={e.id} className="glass-panel grid gap-3 p-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <p className="min-w-0 wrap-anywhere">
                <span dir="auto" className="block font-semibold">
                  {e.title}
                </span>
                <span className="block text-sm">
                  {e.city} ·{" "}
                  {[e.open_price_per_person !== null && `${x("mode-OPEN")} ${f.money(e.open_price_per_person, e.currency)}`, e.private_price_per_group !== null && `${x("mode-PRIVATE")} ${f.money(e.private_price_per_group, e.currency)}`]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
                <span className="badge-info mt-1 inline-block">{t(`status-${e.status}`)}</span>
                {e.review_note && <span className="block text-sm font-semibold text-red-700 dark:text-red-400">{t("note", { reason: e.review_note })}</span>}
              </p>
              <div className="flex flex-wrap gap-2">
                <button type="button" className="btn-quiet min-h-11" aria-expanded={open === e.id} onClick={() => setOpen(open === e.id ? "" : e.id)}>
                  {t(open === e.id ? "close" : "manage")}
                </button>
                {e.status === "DRAFT" && (
                  <button type="button" className="btn min-h-11" onClick={() => act(`experiences/${e.id}/submit`)}>
                    {t("submit")}
                  </button>
                )}
                {e.status === "PUBLISHED" && (
                  <button type="button" className="btn-quiet min-h-11" onClick={() => act(`experiences/${e.id}/pause`)}>
                    {t("pause")}
                  </button>
                )}
                {e.status === "PAUSED" && (
                  <button type="button" className="btn-quiet min-h-11" onClick={() => act(`experiences/${e.id}/resume`)}>
                    {t("resume")}
                  </button>
                )}
                {admin && e.status === "PENDING_APPROVAL" && (
                  <button type="button" className="btn min-h-11" onClick={() => act(`experiences/${e.id}/approve`)}>
                    {t("approve")}
                  </button>
                )}
                {admin && e.status !== "DRAFT" && (
                  <button type="button" className="btn-quiet min-h-11" onClick={() => setRejecting(e)}>
                    {t("reject")}
                  </button>
                )}
              </div>
            </div>
            {current && current.id === e.id && open === e.id && (
              <>
                {admin && (
                  <div className="grid gap-1 text-sm">
                    <p dir="auto" className="whitespace-pre-line wrap-anywhere">{current.description}</p>
                    <p dir="auto">{current.meeting_point_text}</p>
                  </div>
                )}
                {(current.status === "PUBLISHED" || current.status === "PAUSED") && <Slots experience={current} base={base} run={run} />}
                {current.status === "DRAFT" || current.status === "PAUSED" ? (
                  <ExperienceForm key={current.id} admin={admin} experience={current} onSave={(body) => run(() => api(`${base}/experiences/${current.id}`, { method: "PUT", body }))} />
                ) : (
                  <p className="text-sm">{t("locked")}</p>
                )}
              </>
            )}
          </li>
        ))}
      </ul>
      {rejecting && (
        <Modal title={`${t("reject")}: ${rejecting.title}`} onClose={() => setRejecting(null)}>
          <form
            action={(form) => {
              act(`experiences/${rejecting.id}/reject`, { reason: String(form.get("reason")) });
              setRejecting(null);
            }}
            className="grid gap-3"
          >
            <label className="field">
              {t("reason")}
              <textarea name="reason" required minLength={3} maxLength={500} rows={3} className="glass-input" />
            </label>
            <button className="btn min-h-11">{t("send")}</button>
          </form>
        </Modal>
      )}
    </div>
  );
}

type Run = (action?: () => Promise<unknown>) => Promise<boolean>;

function Slots({ experience: e, base, run }: { experience: Experience; base: string; run: Run }) {
  const t = useTranslations("experienceAdmin");
  const x = useTranslations("experience");
  const locale = useLocale();
  const [created, setCreated] = useState<number | null>(null);
  const [cancelling, setCancelling] = useState("");
  const [weekdays, setWeekdays] = useState<number[]>([]);
  const [incomplete, setIncomplete] = useState(false);
  const dayName = new Intl.DateTimeFormat(locale, { weekday: "short" });

  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const from = String(form.get("from"));
    const to = String(form.get("to"));
    // Rentang dan hari berulang harus diisi berdua, supaya tidak diam-diam hanya membuat satu jadwal.
    const half = !!to !== weekdays.length > 0;
    setIncomplete(half);
    if (half) return;
    const body = {
      booking_mode: String(form.get("mode")),
      start_time: String(form.get("start")),
      capacity: Number(form.get("capacity")) || 0,
      // Tanpa tanggal akhir atau hari berulang berarti satu tanggal saja.
      ...(to && weekdays.length > 0 ? { from, to, weekdays } : { dates: [from] }),
    };
    setCreated(null);
    await run(async () => setCreated((await api<{ created: number }>(`${base}/experiences/${e.id}/slots`, { method: "POST", body })).created));
  }

  return (
    <div className="grid gap-3 border-t border-zinc-200 pt-3 dark:border-white/10">
      <h3 className="font-semibold">{t("slots")}</h3>
      <form onSubmit={(event) => void add(event)} className="grid items-end gap-3 sm:grid-cols-3">
        <label className="field">
          {x("mode")}
          <select name="mode" className="glass-input">
            {e.open_price_per_person !== null && <option value="OPEN">{x("mode-OPEN")}</option>}
            {e.private_price_per_group !== null && <option value="PRIVATE">{x("mode-PRIVATE")}</option>}
          </select>
        </label>
        <label className="field">
          {t("startTime")}
          <input type="time" name="start" required className="glass-input" />
        </label>
        <label className="field">
          {t("capacity", { max: e.max_group_size })}
          <input type="number" name="capacity" min={1} max={e.max_group_size} placeholder={String(e.max_group_size)} className="glass-input" />
        </label>
        <label className="field">
          {t("date")}
          <input type="date" name="from" required className="glass-input" />
        </label>
        <label className="field">
          {t("until")}
          <input type="date" name="to" className="glass-input" />
        </label>
        <fieldset className="flex flex-wrap gap-1">
          <legend className="field-label mb-1.5">{t("repeat")}</legend>
          {[1, 2, 3, 4, 5, 6, 0].map((d) => (
            <button
              key={d}
              type="button"
              aria-pressed={weekdays.includes(d)}
              onClick={() => setWeekdays((list) => (list.includes(d) ? list.filter((v) => v !== d) : [...list, d]))}
              className="glass-pill min-h-9 px-3 text-sm font-semibold aria-pressed:bg-brand aria-pressed:text-on-brand"
            >
              {/* 7 Januari 2024 adalah Minggu. */}
              {dayName.format(new Date(2024, 0, 7 + d))}
            </button>
          ))}
        </fieldset>
        <button className="btn min-h-11 sm:col-span-3 sm:justify-self-start">{t("addSlots")}</button>
      </form>
      {incomplete && <p role="alert">{t("repeatHalf")}</p>}
      {created !== null && <p role="status">{t("created", { count: created })}</p>}
      <ul className="grid max-h-80 gap-2 overflow-y-auto">
        {e.slots?.map((s) => (
          <li key={s.id} className="flex flex-wrap items-center justify-between gap-2 text-sm">
            <span>
              {dayLabel(s.slot_date, locale)}, {s.start_time}–{s.end_time} · {x(`mode-${s.booking_mode}`)} · {s.booked_count}/{s.capacity}
              {s.status === "CANCELLED" && ` · ${t("cancelled")}`}
            </span>
            {s.status !== "CANCELLED" && (base === "/admin" || new Date(`${s.slot_date}T${s.start_time}`) > new Date()) && (
              <button type="button" className="btn-quiet min-h-9" onClick={() => setCancelling(s.id)}>
                {t("cancelSlot")}
              </button>
            )}
          </li>
        ))}
      </ul>
      {cancelling && (
        <ConfirmModal
          title={t("cancelSlot")}
          confirm={t("cancelSlot")}
          danger
          busy={false}
          error={null}
          onClose={() => setCancelling("")}
          onConfirm={() => {
            void run(() => api(`${base}/experience-slots/${cancelling}/cancel`, { method: "POST" }));
            setCancelling("");
          }}
        >
          <p>{t("cancelWarning")}</p>
        </ConfirmModal>
      )}
    </div>
  );
}

function ExperienceForm({ admin, experience: e, onSave }: { admin: boolean; experience?: Experience; onSave: (body: Record<string, unknown>) => Promise<unknown> }) {
  const t = useTranslations("experienceAdmin");
  const x = useTranslations("experience");
  const prepare = { check: (file: File) => checkMedia(file, "image"), prepare: toWebp };
  const cover = useUploads<Media>("/provider/media", prepare);
  const gallery = useUploads<Media>("/provider/media", prepare);
  const [keepGallery, setKeepGallery] = useState(e?.gallery_urls ?? []);
  const [steps, setSteps] = useState<ItineraryStep[]>(e?.itinerary ?? [{ time_label: "00:00", title: "", description: "" }, { time_label: "", title: "", description: "" }]);
  const [spaces, setSpaces] = useState<Space[]>([]);
  const [communities, setCommunities] = useState<MyCommunity[]>([]);
  const [saved, setSaved] = useState(false);
  const [busy, setBusy] = useState(false);
  const coverUrl = cover.results[0]?.url ?? e?.cover_image_url ?? "";
  const galleryUrls = [...keepGallery, ...gallery.results.map((m) => m.url)];
  const uploading = [...cover.items, ...gallery.items].some((i) => i.status !== "done" && i.status !== "error");
  const uploadError: ApiError | null = [...cover.items, ...gallery.items].find((i) => i.error)?.error ?? null;

  // Titik kumpul di space sendiri dan komunitas yang diikuti hanya tersedia untuk host.
  useEffect(() => {
    if (admin) return;
    api<Space[]>("/provider/spaces")
      .then((data) => setSpaces(Array.isArray(data) ? data : []))
      .catch(() => undefined);
    api<MyCommunity[]>("/my-communities")
      .then((data) => setCommunities((Array.isArray(data) ? data : []).filter((c) => c.status === "APPROVED" && leads(c.role))))
      .catch(() => undefined);
  }, [admin]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const text = (key: string) => String(form.get(key) ?? "");
    const amount = (key: string) => (text(key) ? Number(text(key)) : null);
    setBusy(true);
    setSaved(false);
    const ok = await onSave({
      title: text("title"),
      summary: text("summary"),
      description: text("description"),
      city: text("city"),
      category: text("category"),
      duration_minutes: Number(text("duration")),
      meeting_point_text: text("meeting"),
      ...parsePoint(text("point")),
      // Daftarnya mungkin belum termuat; pilihan lama jangan ikut hilang.
      meeting_space_id: form.has("space") ? text("space") : (e?.meeting_space_id ?? ""),
      community_id: form.has("community") ? text("community") : (e?.community_id ?? ""),
      included_items: lines(text("included")),
      excluded_items: lines(text("excluded")),
      cover_image_url: coverUrl,
      gallery_urls: galleryUrls,
      open_price_per_person: amount("open"),
      private_price_per_group: amount("group"),
      max_group_size: Number(text("max")),
      itinerary: steps,
      transport: String(form.get("transport")),
      activity_level: String(form.get("activity")),
    });
    setSaved(ok === true);
    setBusy(false);
  }

  const input = (name: string, label: string, value: string | number | null | undefined, props: React.InputHTMLAttributes<HTMLInputElement>) => (
    <label className="field">
      {label}
      <input name={name} defaultValue={value ?? ""} dir="auto" className="glass-input min-w-0" {...props} />
    </label>
  );
  const area = (name: string, label: string, value: string | undefined, rows: number, props: React.TextareaHTMLAttributes<HTMLTextAreaElement> = {}) => (
    <label className="field sm:col-span-2">
      {label}
      <textarea name={name} defaultValue={value} rows={rows} dir="auto" className="glass-input" {...props} />
    </label>
  );
  const edit = (i: number, patch: Partial<ItineraryStep>) => setSteps((list) => list.map((s, n) => (n === i ? { ...s, ...patch } : s)));

  return (
    <form onSubmit={(event) => void submit(event)} className="glass-panel grid gap-3 p-5 sm:grid-cols-2">
      {input("title", t("titleField"), e?.title, { required: true, minLength: 5, maxLength: 120 })}
      {input("city", x("city"), e?.city, { required: true, minLength: 2, maxLength: 80 })}
      <label className="field">
        {x("category")}
        <select name="category" defaultValue={e?.category ?? "walking-tour"} className="glass-input">
          {EXPERIENCE_CATEGORIES.map((c) => (
            <option key={c} value={c}>
              {x(`category-${c}`)}
            </option>
          ))}
        </select>
      </label>
      {input("duration", t("duration"), e?.duration_minutes ?? 120, { type: "number", required: true, min: 30, max: 720 })}
      {area("summary", t("summary"), e?.summary, 2, { required: true, minLength: 10, maxLength: 200 })}
      {area("description", t("description"), e?.description, 5, { required: true, minLength: 30, maxLength: 4000 })}
      {input("open", t("openPrice"), e?.open_price_per_person, { type: "number", min: 1 })}
      {input("group", t("groupPrice"), e?.private_price_per_group, { type: "number", min: 1 })}
      {input("max", t("maxGroup"), e?.max_group_size ?? 8, { type: "number", required: true, min: 1, max: 50 })}
      {input("meeting", x("meeting"), e?.meeting_point_text, { required: true, minLength: 5, maxLength: 300 })}
      {input("point", t("point"), pointText(e), { pattern: POINT_PATTERN, placeholder: "-6.9147, 107.6024" })}
      {spaces.length > 0 && (
        <label className="field">
          {t("venue")}
          <select name="space" defaultValue={e?.meeting_space_id ?? ""} className="glass-input">
            <option value="">{t("none")}</option>
            {spaces.map((s) => (
              <option key={s.id} value={s.id}>
                {s.title}
              </option>
            ))}
          </select>
        </label>
      )}
      {communities.length > 0 && (
        <label className="field">
          {t("community")}
          <select name="community" key={communities.length} defaultValue={e?.community_id ?? new URLSearchParams(window.location.search).get("community") ?? ""} className="glass-input">
            <option value="">{t("none")}</option>
            {communities.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </label>
      )}
      {(["transport", "activity"] as const).map((name) => (
        <label key={name} className="field">
          {x(name)}
          <select name={name} defaultValue={(name === "transport" ? e?.transport : e?.activity_level) ?? undefined} className="glass-input">
            {(name === "transport" ? (["walk", "public", "vehicle", "mixed"] as const) : (["light", "moderate", "high"] as const)).map((v) => (
              <option key={v} value={v}>
                {x(`${name}-${v}` as "transport-walk")}
              </option>
            ))}
          </select>
        </label>
      ))}
      <fieldset className="grid gap-2 sm:col-span-2">
        <legend className="field-label mb-1.5">{x("itinerary")}</legend>
        {steps.map((s, i) => (
          <div key={i} className="grid gap-2 sm:grid-cols-[6rem_1fr_2fr_6rem_auto]">
            <input value={s.time_label} onChange={(ev) => edit(i, { time_label: ev.target.value })} required maxLength={10} aria-label={t("stepTime", { n: i + 1 })} className="glass-input min-w-0" />
            <input value={s.title} onChange={(ev) => edit(i, { title: ev.target.value })} required minLength={2} maxLength={120} placeholder={t("stepTitle")} aria-label={t("stepTitleN", { n: i + 1 })} className="glass-input min-w-0" />
            <input value={s.description} onChange={(ev) => edit(i, { description: ev.target.value })} maxLength={600} placeholder={t("stepText")} aria-label={t("stepTextN", { n: i + 1 })} className="glass-input min-w-0" />
            <input type="number" min={0} max={600} value={s.stay_minutes || ""} onChange={(ev) => edit(i, { stay_minutes: Number(ev.target.value) })} placeholder={t("stepStay")} aria-label={t("stepStayN", { n: i + 1 })} className="glass-input min-w-0" />
            <button type="button" className="btn-quiet min-h-11" disabled={steps.length <= 2} onClick={() => setSteps((list) => list.filter((_, n) => n !== i))}>
              {t("remove")}
            </button>
          </div>
        ))}
        <button type="button" className="btn-quiet min-h-11 justify-self-start" disabled={steps.length >= 20} onClick={() => setSteps((list) => [...list, { time_label: "", title: "", description: "" }])}>
          {t("addStep")}
        </button>
      </fieldset>
      {area("included", t("includedField"), e?.included_items.join("\n"), 3)}
      {area("excluded", t("excludedField"), e?.excluded_items.join("\n"), 3)}
      <label className="field">
        {t("cover")}
        <input
          type="file"
          accept="image/*"
          className="glass-input min-w-0"
          onChange={(ev) => {
            cover.clear();
            cover.add(Array.from(ev.target.files ?? []).slice(0, 1));
          }}
        />
      </label>
      <label className="field">
        {t("galleryField")}
        <input type="file" accept="image/*" multiple className="glass-input min-w-0" onChange={(ev) => gallery.add(Array.from(ev.target.files ?? []).slice(0, 8 - galleryUrls.length))} />
      </label>
      {(coverUrl || galleryUrls.length > 0) && (
        <ul className="flex flex-wrap gap-2 sm:col-span-2">
          {coverUrl && (
            <li>
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={coverUrl} alt={t("cover")} className="h-24 rounded-xl object-cover ring-2 ring-brand" />
            </li>
          )}
          {galleryUrls.map((url) => (
            <li key={url} className="grid gap-1">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={url} alt="" className="h-24 rounded-xl object-cover" />
              {keepGallery.includes(url) && (
                <button type="button" className="text-xs underline" onClick={() => setKeepGallery((list) => list.filter((u) => u !== url))}>
                  {t("remove")}
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
      <div className="sm:col-span-2">
        <FormError error={uploadError} />
      </div>
      <div className="sm:col-span-2">
        <Success>{saved ? t("saved") : null}</Success>
      </div>
      <button className="btn sm:col-span-2 sm:justify-self-start" disabled={busy || uploading}>
        {t("save")}
      </button>
    </form>
  );
}
