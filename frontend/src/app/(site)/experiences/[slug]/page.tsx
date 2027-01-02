import { mapUrl } from "@/lib/point";
import { Check, MapPin, UsersRound, X } from "lucide-react";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { cache } from "react";
import { api, toApiError } from "@/lib/api";
import { durationParts, type Experience } from "@/lib/experience";
import { BookingCard } from "./BookingCard";

export const dynamic = "force-dynamic";

const getExperience = cache(async (slug: string) => {
  try {
    return await api<Experience>(`/experiences/${encodeURIComponent(slug)}`);
  } catch (err) {
    if (toApiError(err).status === 404) notFound();
    throw err;
  }
});

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const x = await getExperience((await params).slug);
  return { title: x.title, description: x.summary, openGraph: x.cover_image_url ? { images: [x.cover_image_url] } : undefined };
}

export default async function ExperiencePage({ params }: { params: Promise<{ slug: string }> }) {
  const [x, t] = await Promise.all([getExperience((await params).slug), getTranslations("experience")]);
  const { h, m } = durationParts(x.duration_minutes);
  const photos = [x.cover_image_url, ...x.gallery_urls].filter(Boolean);

  return (
    <div className="mx-auto grid w-full max-w-7xl grid-cols-1 gap-6 xl:px-6">
      <header className="grid gap-2">
        <h1 dir="auto">{x.title}</h1>
        <p className="text-sm text-zinc-500 dark:text-zinc-400">
          {[x.city, t(`category-${x.category}`), h > 0 && t("hours", { count: h }), m > 0 && t("minutes", { count: m })].filter(Boolean).join(" · ")}
        </p>
      </header>
      <div className="grid grid-cols-1 items-start gap-8 lg:grid-cols-[minmax(0,1fr)_24rem]">
        <div className="grid grid-cols-1 gap-8">
          {photos.length > 0 && (
            <ul aria-label={t("gallery")} className="grid grid-cols-3 gap-2">
              {photos.map((url, i) => (
                <li key={url} className={i === 0 ? "col-span-3 aspect-[16/9]" : "aspect-[4/3]"}>
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img src={url} alt="" loading={i === 0 ? "eager" : "lazy"} className="size-full rounded-2xl object-cover" />
                </li>
              ))}
            </ul>
          )}
          <div className="flex flex-wrap items-center gap-2">
            {x.host_name && <span className="badge-info">{t("hostedBy", { name: x.host_name })}</span>}
            {x.community && (
              <Link href={`/community/${x.community.slug}`} className="badge-info flex items-center gap-1 underline">
                <UsersRound className="size-3.5" strokeWidth={1.75} aria-hidden />
                <span dir="auto">{x.community.name}</span>
              </Link>
            )}
            <span className="badge-info">{t("upTo", { count: x.max_group_size })}</span>
            {x.transport && <span className="badge-info">{t(`transport-${x.transport as "walk"}`)}</span>}
            {x.activity_level && <span className="badge-info">{t(`activity-${x.activity_level as "light"}`)}</span>}
          </div>
          <p dir="auto" className="max-w-prose whitespace-pre-line wrap-anywhere">
            {x.description}
          </p>
          <section aria-labelledby="itinerary" className="grid gap-3">
            <h2 id="itinerary">{t("itinerary")}</h2>
            <ol className="relative ms-2 grid gap-5 border-s-2 border-zinc-200 ps-6 dark:border-white/15">
              {x.itinerary.map((s, i) => (
                <li key={i} className="relative">
                  <span aria-hidden className="absolute top-1.5 -start-[calc(1.5rem+7px)] size-3 rounded-full bg-brand" />
                  <p className="text-sm font-semibold text-zinc-500 dark:text-zinc-400">{s.time_label}
                    {!!s.stay_minutes && ` · ${t("stay", { count: s.stay_minutes })}`}
                  </p>
                  <p dir="auto" className="font-semibold">
                    {s.title}
                  </p>
                  {s.description && (
                    <p dir="auto" className="text-sm wrap-anywhere">
                      {s.description}
                    </p>
                  )}
                </li>
              ))}
            </ol>
          </section>
          <section aria-labelledby="meeting" className="grid gap-3">
            <h2 id="meeting">{t("meeting")}</h2>
            <p className="flex items-start gap-2">
              <MapPin className="mt-0.5 size-5 shrink-0" strokeWidth={1.5} aria-hidden />
              <span dir="auto">{x.meeting_point_text}</span>
            </p>
            {mapUrl(x) && (
              <a href={mapUrl(x) ?? undefined} target="_blank" rel="noopener noreferrer" className="w-fit font-semibold underline underline-offset-4">
                {t("openMap")}
              </a>
            )}
            {x.meeting_space && (
              <Link href={`/spaces/${x.meeting_space.slug}`} className="glass-panel flex items-center justify-between gap-3 p-4 font-semibold transition-transform hover:-translate-y-0.5">
                <span dir="auto">{x.meeting_space.name}</span>
                <span className="text-sm underline">{t("viewVenue")}</span>
              </Link>
            )}
          </section>
          {(x.included_items.length > 0 || x.excluded_items.length > 0) && (
            <div className="grid gap-6 sm:grid-cols-2">
              {([["included", x.included_items, Check], ["excluded", x.excluded_items, X]] as const).map(
                ([key, list, Icon]) =>
                  list.length > 0 && (
                    <section key={key} className="grid content-start gap-2">
                      <h2 className="text-lg">{t(key)}</h2>
                      <ul className="grid gap-2">
                        {list.map((item) => (
                          <li key={item} className="flex items-start gap-2">
                            <Icon className={`mt-0.5 size-5 shrink-0 ${key === "included" ? "text-emerald-600" : "text-zinc-400"}`} strokeWidth={1.75} aria-hidden />
                            <span dir="auto">{item}</span>
                          </li>
                        ))}
                      </ul>
                    </section>
                  ),
              )}
            </div>
          )}
        </div>
        <aside className="lg:sticky lg:top-28">
          <BookingCard experience={x} />
        </aside>
      </div>
    </div>
  );
}
