import { ExternalLink, MapPin, UsersRound } from "lucide-react";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { getLocale, getTranslations } from "next-intl/server";
import { cache } from "react";
import { CommunityCover } from "@/components/CommunityCover";
import { EventCard } from "@/components/EventCard";
import { MemberFaces } from "@/components/MemberFaces";
import { api, toApiError } from "@/lib/api";
import type { Community } from "@/lib/community";
import { getEvents } from "@/lib/events";
import { JoinRequestBox } from "./JoinRequestBox";

export const dynamic = "force-dynamic";

const getCommunity = cache(async (slug: string) => {
  try {
    return await api<Community>(`/communities/${encodeURIComponent(slug)}`);
  } catch (err) {
    if (toApiError(err).status === 404) notFound();
    throw err;
  }
});

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const c = await getCommunity((await params).slug);
  return { title: c.name, description: c.description.slice(0, 160) };
}

export default async function CommunityDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const [c, t, events, locale] = await Promise.all([getCommunity((await params).slug), getTranslations("community"), getEvents({ perPage: 24 }), getLocale()]);
  // Event mendatang di kota yang sama; "Jakarta" cocok dengan "Jakarta Selatan".
  const city = c.city.toLowerCase();
  const hosted = (events?.events ?? []).filter((e) => e.community_id === c.id);
  const nearby = (events?.events ?? []).filter((e) => e.community_id !== c.id && (e.city.toLowerCase().includes(city) || city.includes(e.city.toLowerCase() || "\u0000"))).slice(0, 4);

  return (
    <div className="mx-auto grid w-full max-w-4xl grid-cols-1 gap-6">
      <CommunityCover url={c.cover_image_url} className="aspect-[3/1] min-h-40 rounded-[28px]" />
      <header className="grid gap-3">
        <h1 dir="auto">{c.name}</h1>
        <p className="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm">
          <span className="flex items-center gap-1">
            <MapPin className="size-4" strokeWidth={1.5} aria-hidden />
            {c.city} · {t(`category-${c.category}`)}
          </span>
          <span className="badge-info flex items-center gap-1">
            <UsersRound className="size-3.5" strokeWidth={1.75} aria-hidden />
            {t("members", { count: c.member_count })}
          </span>
          <MemberFaces community={c} size="sm" />
        </p>
        <JoinRequestBox slug={c.slug} />
        {c.invite_url && (
          <a href={c.invite_url} target="_blank" rel="noopener noreferrer nofollow" className="btn min-h-11 w-fit gap-2">
            {t(`join-${c.platform}`)}
            <ExternalLink className="size-4 rtl:-scale-x-100" strokeWidth={1.75} aria-hidden />
          </a>
        )}
      </header>
      <section className="glass-panel p-5">
        <p dir="auto" className="whitespace-pre-line wrap-anywhere">
          {c.description}
        </p>
      </section>
      {hosted.length > 0 && (
        <section aria-labelledby="community-hosted" className="grid gap-3">
          <h2 id="community-hosted">{t("hosted")}</h2>
          <ul className="grid gap-3 sm:grid-cols-2">
            {hosted.map((e) => (
              <li key={e.id}>
                <EventCard event={e} locale={locale} pinnedLabel={t("pinned")} />
              </li>
            ))}
          </ul>
        </section>
      )}
      {nearby.length > 0 && (
        <section aria-labelledby="community-events" className="grid gap-3">
          <h2 id="community-events">{t("events", { city: c.city })}</h2>
          <ul className="grid gap-3 sm:grid-cols-2">
            {nearby.map((e) => (
              <li key={e.id}>
                <EventCard event={e} locale={locale} pinnedLabel={t("pinned")} />
              </li>
            ))}
          </ul>
        </section>
      )}
      <Link href="/community" className="w-fit font-semibold underline underline-offset-4">
        {t("back")}
      </Link>
    </div>
  );
}
