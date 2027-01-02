"use client";

import { submitKeeping } from "@/lib/submitKeeping";
import { useConfirm } from "@/lib/useConfirm";
import { CalendarDays, Route } from "lucide-react";
import Link from "next/link";
import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { Avatar } from "@/components/Avatar";
import { FormError } from "@/components/FormError";
import { Pills } from "@/components/Pills";
import { api } from "@/lib/api";
import { leads, type CommunityListing, type Integrations, type JoinRequest, type Membership, type MyCommunity } from "@/lib/community";
import { capabilities, HOSTING_HOME } from "@/lib/roles";
import { useAdminActions } from "@/lib/useAdminActions";
import { useSession } from "@/lib/useSession";

const TABS = ["requests", "members", "listings", "integrations"] as const;

interface Data {
  community: MyCommunity;
  requests: JoinRequest[];
  listings: CommunityListing[];
  integrations: Integrations;
}

/** Panel pendiri dan leader. Haknya diperiksa backend di setiap request. */
export function CommunityPanel({ slug }: { slug: string }) {
  const t = useTranslations("community");
  const [tab, setTab] = useState<string>("requests");
  const [data, setData] = useState<Data | null>(null);
  const [denied, setDenied] = useState(false);

  const load = useCallback(async () => {
    const m = await api<Membership>(`/communities/${encodeURIComponent(slug)}/membership`);
    if (!leads(m.role) || m.status !== "APPROVED") return setDenied(true);
    const path = `/communities/${m.community_id}`;
    const [community, requests, listings, integrations] = await Promise.all([
      api<MyCommunity>(`/my-communities/${m.community_id}`),
      api<JoinRequest[]>(`${path}/requests`),
      // Daftar acara ada di booking-service; panel tetap jalan walau ia mati.
      api<CommunityListing[]>(`/host${path}/listings`).catch(() => []),
      api<Integrations>(`${path}/integrations`),
    ]);
    setData({ community, requests: requests ?? [], listings: listings ?? [], integrations });
  }, [slug]);
  const { error, run } = useAdminActions(load);
  const { ask, dialog } = useConfirm();

  if (denied) return <p className="glass-panel mx-auto w-full max-w-md p-6">{t("leadersOnly")}</p>;
  const c = data?.community;
  const path = `/communities/${c?.id}`;

  return (
    <div className="mx-auto grid w-full max-w-3xl grid-cols-1 gap-5">
      <header className="grid gap-1">
        <h1 dir="auto">{c?.name ?? t("managePanel")}</h1>
        <Link href={`/community/${slug}`} className="w-fit text-sm font-semibold underline underline-offset-4">
          {t("openPage")}
        </Link>
      </header>
      {dialog}
      <FormError error={error} />
      {!data && !error && <p role="status">{t("loading")}</p>}
      {data && (
        <Pills
          label={t("managePanel")}
          items={TABS.map((x) => ({ value: x, label: x === "requests" && data.requests.length > 0 ? `${t(`tab-${x}`)} (${data.requests.length})` : t(`tab-${x}`) }))}
          value={tab}
          onChange={setTab}
        />
      )}

      {data && tab === "requests" && (
        <section className="glass-panel grid grid-cols-1 gap-4 p-5">
          {data.requests.length === 0 && <p>{t("noRequests")}</p>}
          <ul className="grid grid-cols-1 gap-4">
            {data.requests.map((r) => (
              <li key={r.user_id} className="flex flex-wrap items-start gap-3">
                <Avatar name={r.name} url={r.avatar_url} size="md" />
                <div className="min-w-0 flex-1">
                  <p dir="auto" className="font-semibold">
                    {r.name}
                  </p>
                  {r.join_message && (
                    <p dir="auto" className="text-sm whitespace-pre-line wrap-anywhere">
                      {r.join_message}
                    </p>
                  )}
                </div>
                <div className="flex gap-2">
                  <button type="button" className="btn min-h-11" onClick={() => void run(() => api(`${path}/requests/${r.user_id}/approve`, { method: "POST" }))}>
                    {t("approve")}
                  </button>
                  <button type="button" className="btn-quiet min-h-11" onClick={() => ask(t("reject"), () => run(() => api(`${path}/requests/${r.user_id}/reject`, { method: "POST" })))}>
                    {t("reject")}
                  </button>
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}

      {data && tab === "members" && c && (
        <section className="glass-panel grid grid-cols-1 gap-3 p-5">
          <h2 className="text-lg">{t("membersTitle", { count: c.member_count })}</h2>
          <ul className="grid grid-cols-1 gap-3">
            {c.members?.map((m) => (
              <li key={m.id} className="flex flex-wrap items-center gap-3">
                <Avatar name={m.name} url={m.avatar_url} />
                <span className="min-w-0 flex-1">
                  <span dir="auto">{m.name}</span> {m.role !== "MEMBER" && <span className="badge-info">{t(m.role === "FOUNDER" ? "founder" : "leader")}</span>}
                </span>
                {m.role === "MEMBER" && (
                  <button type="button" className="btn-quiet min-h-11 text-sm" onClick={() => ask(t("makeLeader"), () => run(() => api(`${path}/leaders`, { method: "POST", body: { user_id: m.user_id } })))}>
                    {t("makeLeader")}
                  </button>
                )}
                {m.role === "LEADER" && c.role === "FOUNDER" && (
                  <button type="button" className="btn-quiet min-h-11 text-sm" onClick={() => ask(t("demote"), () => run(() => api(`${path}/leaders/${m.id}`, { method: "DELETE" })))}>
                    {t("demote")}
                  </button>
                )}
                {(m.role === "MEMBER" || (m.role === "LEADER" && c.role === "FOUNDER")) && (
                  <button type="button" className="btn-quiet min-h-11 text-sm" onClick={() => ask(t("remove"), () => run(() => api(`${path}/members/${m.id}`, { method: "DELETE" })))}>
                    {t("remove")}
                  </button>
                )}
              </li>
            ))}
          </ul>
        </section>
      )}

      {data && tab === "listings" && c && <Listings community={c} listings={data.listings} />}

      {data && tab === "integrations" && (
        <>
          <Link href={`/community/${slug}/inbox`} className="btn min-h-11 justify-center">
            {t("openInbox")}
          </Link>
          <IntegrationForm value={data.integrations} save={(body) => run(() => api(`${path}/integrations`, { method: "PUT", body }))} />
        </>
      )}
    </div>
  );
}

function Listings({ community: c, listings }: { community: MyCommunity; listings: CommunityListing[] }) {
  const t = useTranslations("community");
  const enabled = capabilities(useSession()?.user);
  // Yang belum punya jenis hosting itu diarahkan mengaktifkannya dulu, lalu kembali ke sini.
  const create = (goal: "events" | "experiences") => {
    const target = `${HOSTING_HOME[goal]}?community=${c.id}`;
    return enabled.includes(goal) ? target : `/become-spaceowner?${new URLSearchParams({ goals: goal, next: target })}`;
  };
  return (
    <section className="glass-panel grid grid-cols-1 gap-4 p-5">
      {c.status !== "APPROVED" && <p>{t("publishedFirst")}</p>}
      {c.status === "APPROVED" && (
        <div className="flex flex-wrap gap-2">
          <Link href={create("events")} className="btn min-h-11 gap-2">
            <CalendarDays className="size-4" strokeWidth={1.75} aria-hidden />
            {t("createEvent")}
          </Link>
          <Link href={create("experiences")} className="btn-quiet min-h-11 gap-2">
            <Route className="size-4" strokeWidth={1.75} aria-hidden />
            {t("createExperience")}
          </Link>
        </div>
      )}
      {listings.length === 0 && <p>{t("noListings")}</p>}
      <ul className="grid grid-cols-1 gap-2">
        {listings.map((l) => (
          <li key={`${l.kind}-${l.slug}`} className="flex items-center justify-between gap-3">
            {l.status === "PUBLISHED" ? (
              <Link href={`/${l.kind}s/${l.slug}`} dir="auto" className="min-w-0 truncate font-semibold underline underline-offset-4">
                {l.title}
              </Link>
            ) : (
              <span dir="auto" className="min-w-0 truncate">
                {l.title}
              </span>
            )}
            <span className="badge-info shrink-0">{t(l.status === "PUBLISHED" ? "listingLive" : "listingNotLive")}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}

function IntegrationForm({ value, save }: { value: Integrations; save: (body: Record<string, string>) => Promise<boolean> }) {
  const t = useTranslations("community");
  const [platform, setPlatform] = useState(value.webhook_platform);
  const [saved, setSaved] = useState(false);
  const channel = value.platform === "discord" || value.platform === "slack" ? value.channel_url : "";
  return (
    <form
      onSubmit={submitKeeping(async (form) => {
        const link = String(form.get("channel") ?? "").trim();
        setSaved(
          await save({
            webhook_platform: platform,
            external_webhook_url: String(form.get("url") ?? ""),
            // Link grup lain (WhatsApp, Telegram) tidak terhapus karena kolom kosong.
            ...((link || channel) && { channel_url: link }),
          }),
        );
        return false;
      })}
      className="glass-panel grid grid-cols-1 gap-4 p-5"
    >
      <label className="field">
        {t("webhookPlatform")}
        <select value={platform} onChange={(e) => setPlatform(e.target.value as Integrations["webhook_platform"])} className="glass-input">
          <option value="NONE">{t("webhookNone")}</option>
          <option value="DISCORD">Discord</option>
          <option value="SLACK">Slack</option>
        </select>
      </label>
      {platform !== "NONE" && (
        <label className="field">
          {t("webhookUrl")}
          <input name="url" type="url" maxLength={300} className="glass-input" placeholder={value.external_webhook_url || "https://"} />
          {value.external_webhook_url && <span className="text-xs text-zinc-500 dark:text-zinc-400">{t("webhookKeep")}</span>}
        </label>
      )}
      <label className="field">
        {t("channelUrl")}
        <input name="channel" type="url" maxLength={300} defaultValue={channel} className="glass-input" placeholder="https://discord.gg/…" />
      </label>
      <button className="btn min-h-11">{t("save")}</button>
      {saved && <p role="status">{t("integrationSaved")}</p>}
    </form>
  );
}
