"use client";

import { submitKeeping } from "@/lib/submitKeeping";
import { useConfirm } from "@/lib/useConfirm";
import { Check, Circle, Copy } from "lucide-react";
import Link from "next/link";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { CommunityCover } from "@/components/CommunityCover";
import { FormError } from "@/components/FormError";
import { api } from "@/lib/api";
import { COMMUNITY_CATEGORIES, COMMUNITY_PLATFORMS, MIN_MEMBERS, leads, type MyCommunity } from "@/lib/community";
import { useAdminActions } from "@/lib/useAdminActions";

/** Buat komunitas, ajak anggota, lalu ajukan. Daftar di atas memuat semua komunitas yang dibuat atau diikuti. */
export function CommunityStudio() {
  const t = useTranslations("community");
  const [list, setList] = useState<MyCommunity[] | null>(null);
  // null: formulir komunitas baru.
  const [selected, setSelected] = useState<string | null>(null);
  const [current, setCurrent] = useState<MyCommunity | null>(null);
  const load = useCallback(async () => {
    setList(await api<MyCommunity[]>("/my-communities"));
    setCurrent(selected ? await api<MyCommunity>(`/my-communities/${selected}`) : null);
  }, [selected]);
  const { error, run } = useAdminActions(load);

  return (
    <div className="mx-auto grid w-full max-w-3xl grid-cols-1 gap-5">
      <header className="grid gap-2">
        <h1>{t("studio")}</h1>
        <p className="text-zinc-600 dark:text-zinc-300">{t("studioIntro", { count: MIN_MEMBERS })}</p>
      </header>
      {list && list.length > 0 && (
        <nav aria-label={t("mine")} className="flex flex-wrap gap-2">
          {list.map((c) => (
            <button key={c.id} type="button" aria-pressed={c.id === selected} onClick={() => setSelected(c.id)} className="glass-pill flex min-h-11 items-center gap-2 px-4 text-sm font-semibold aria-pressed:bg-brand aria-pressed:text-on-brand">
              <span dir="auto">{c.name}</span>
              <span className={c.id === selected ? "rounded-full bg-white px-2 py-0.5 text-xs text-zinc-900" : "badge-info"}>{t(`status-${c.status}`)}</span>
            </button>
          ))}
          <button type="button" aria-pressed={selected === null} onClick={() => setSelected(null)} className="glass-pill min-h-11 px-4 text-sm font-semibold aria-pressed:bg-brand aria-pressed:text-on-brand">
            {t("new")}
          </button>
        </nav>
      )}
      <FormError error={error} />
      {!list && !error && <p role="status">{t("loading")}</p>}
      {list && selected === null && (
        <Details
          key="new"
          save={async (body) => {
            let id = "";
            if (await run(async () => void (id = (await api<MyCommunity>("/communities", { method: "POST", body })).id))) setSelected(id);
          }}
        />
      )}
      {current && current.id === selected && <Manage community={current} run={run} />}
    </div>
  );
}

type Run = (action?: () => Promise<unknown>) => Promise<boolean>;

function Details({ community, save }: { community?: MyCommunity; save: (body: Record<string, string>) => void }) {
  const t = useTranslations("community");
  return (
    <form
      onSubmit={submitKeeping(async (form) => {
        await save(Object.fromEntries([...form].map(([k, v]) => [k, String(v)])));
        return false;
      })}
      className="glass-panel grid gap-4 p-5 sm:grid-cols-2"
    >
      <label className="field sm:col-span-2">
        {t("name")}
        <input name="name" required minLength={3} maxLength={80} defaultValue={community?.name} className="glass-input" />
      </label>
      <label className="field sm:col-span-2">
        {t("description")}
        <textarea name="description" required minLength={20} maxLength={2000} rows={4} defaultValue={community?.description} className="glass-input" />
      </label>
      <label className="field">
        {t("city")}
        <input name="city" required minLength={2} maxLength={80} defaultValue={community?.city} className="glass-input" />
      </label>
      <label className="field">
        {t("category")}
        <select name="category" defaultValue={community?.category ?? "photography"} className="glass-input">
          {COMMUNITY_CATEGORIES.map((c) => (
            <option key={c} value={c}>
              {t(`category-${c}`)}
            </option>
          ))}
        </select>
      </label>
      <label className="field">
        {t("platform")}
        <select name="platform" defaultValue={community?.platform ?? "whatsapp"} className="glass-input">
          {COMMUNITY_PLATFORMS.map((p) => (
            <option key={p} value={p}>
              {t(`platform-${p}`)}
            </option>
          ))}
        </select>
      </label>
      <label className="field">
        {t("inviteUrl")}
        <input type="url" name="invite_url" maxLength={300} placeholder="https://" defaultValue={community?.invite_url} className="glass-input" />
      </label>
      <button className="btn min-h-11 sm:col-span-2">{t("save")}</button>
    </form>
  );
}

function Manage({ community: c, run }: { community: MyCommunity; run: Run }) {
  const t = useTranslations("community");
  const { ask, dialog } = useConfirm();
  const [copied, setCopied] = useState(false);
  const [sent, setSent] = useState(false);
  const leader = leads(c.role);
  const editable = leader && (c.status === "DRAFT" || c.status === "REJECTED");
  const enough = c.member_count >= MIN_MEMBERS;
  const link = c.invite_code ? `${typeof window === "undefined" ? "" : window.location.origin}/community/join?code=${c.invite_code}` : "";
  const path = `/communities/${c.id}`;

  const steps = [
    { done: true, label: t("stepDetails") },
    { done: enough, label: t("stepMembers", { count: Math.min(c.member_count, MIN_MEMBERS), min: MIN_MEMBERS }) },
    { done: c.status === "PENDING_APPROVAL" || c.status === "APPROVED", label: t("stepSubmit") },
  ];

  return (
    <>
      <section className="glass-panel grid gap-3 p-5" aria-label={t("checklist")}>
        <ul className="grid gap-2">
          {steps.map((s) => (
            <li key={s.label} className="flex items-center gap-2">
              {s.done ? <Check className="size-5 text-emerald-600" strokeWidth={2} aria-hidden /> : <Circle className="size-5 text-zinc-400" strokeWidth={1.5} aria-hidden />}
              <span>{s.label}</span>
              <span className="sr-only">{s.done ? t("done") : t("notDone")}</span>
            </li>
          ))}
        </ul>
        {c.status === "REJECTED" && (
          <p role="alert" className="text-sm font-semibold text-red-700 dark:text-red-400">
            {t("rejected", { reason: c.rejection_reason })}
          </p>
        )}
        {c.status === "PENDING_APPROVAL" && <p role="status">{t("waiting")}</p>}
        {c.status === "APPROVED" && (
          <div className="flex flex-wrap gap-2">
            <Link href={`/community/${c.slug}`} className="btn-quiet min-h-11 w-fit">
              {t("openPage")}
            </Link>
            {leader && (
              <Link href={`/community/${c.slug}/manage`} className="btn min-h-11 w-fit">
                {t("managePanel")}
              </Link>
            )}
          </div>
        )}
        {editable && (
          <button type="button" disabled={!enough} onClick={() => void run(() => api(`${path}/submit`, { method: "POST" }))} className="btn min-h-11">
            {t("submit")}
          </button>
        )}
      </section>

      {dialog}
      <section className="glass-panel grid gap-3 p-5">
        <h2 className="text-lg">{t("membersTitle", { count: c.member_count })}</h2>
        {leader && (
          <>
            <ul className="grid gap-2">
              {c.members?.map((m) => (
                <li key={m.id} className="flex items-center justify-between gap-3">
                  <span dir="auto">
                    {m.name} {leads(m.role) && <span className="badge-info">{t(m.role === "FOUNDER" ? "founder" : "leader")}</span>}
                  </span>
                  {m.role === "MEMBER" && (
                    <button type="button" className="btn-quiet min-h-9 text-sm" onClick={() => ask(t("remove"), () => run(() => api(`${path}/members/${m.id}`, { method: "DELETE" })))}>
                      {t("remove")}
                    </button>
                  )}
                </li>
              ))}
            </ul>
            <div className="grid gap-1.5">
              <span className="field-label">{t("inviteLink")}</span>
              <div className="flex gap-2">
                <input readOnly value={link} aria-label={t("inviteLink")} className="glass-input min-w-0 flex-1" onFocus={(e) => e.target.select()} />
                <button type="button" className="btn-quiet min-h-11 gap-2" onClick={() => void navigator.clipboard?.writeText(link).then(() => setCopied(true))}>
                  <Copy className="size-4" strokeWidth={1.75} aria-hidden />
                  {copied ? t("copied") : t("copy")}
                </button>
              </div>
            </div>
            <form
              onSubmit={submitKeeping(async (form) => {
                const ok = await run(() => api(`${path}/invite-member`, { method: "POST", body: { email: String(form.get("email")) } }));
                setSent(ok);
                return ok;
              })}
              className="flex flex-wrap items-end gap-2"
            >
              <label className="field min-w-0 flex-1">
                {t("inviteEmail")}
                <input type="email" name="email" required maxLength={254} className="glass-input" />
              </label>
              <button className="btn-quiet min-h-11">{t("sendInvite")}</button>
            </form>
            {sent && <p role="status">{t("inviteSent")}</p>}
          </>
        )}
      </section>

      {editable && (
        <>
          <section className="glass-panel grid gap-3 p-5">
            <h2 className="text-lg">{t("cover")}</h2>
            <CommunityCover url={c.cover_image_url} className="aspect-[3/1] rounded-2xl" />
            <input
              type="file"
              accept="image/jpeg,image/png,image/webp"
              aria-label={t("cover")}
              onChange={(e) => {
                const file = e.target.files?.[0];
                if (!file) return;
                const body = new FormData();
                body.append("file", file);
                void run(() => api(`${path}/cover`, { method: "POST", body }));
              }}
            />
          </section>
          <Details key={c.id} community={c} save={(body) => void run(() => api(path, { method: "PUT", body }))} />
        </>
      )}
    </>
  );
}
