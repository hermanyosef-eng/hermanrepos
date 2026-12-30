import { ArrowLeft, CalendarDays, MapPin } from "lucide-react";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { getLocale, getTranslations } from "next-intl/server";
import { cache } from "react";
import { SafeHtml } from "@/components/SafeHtml";
import { Showcase } from "@/components/Showcase";
import { eventWhen, getEvent } from "@/lib/events";

interface Props {
  params: Promise<{ slug: string }>;
}

const find = cache(async (slug: string) => {
  const event = await getEvent(slug);
  if (event === undefined) notFound();
  return event;
});

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const event = await find((await params).slug);
  if (!event) return { title: (await getTranslations("meta"))("events") };
  return { title: event.title, description: event.excerpt, openGraph: { title: event.title, description: event.excerpt, ...(event.image && { images: [event.image] }) } };
}

export default async function EventPage({ params }: Props) {
  const [event, t, locale] = await Promise.all([find((await params).slug), getTranslations("events"), getLocale()]);
  return (
    <div className="grid gap-4">
      <Link href="/events" className="btn-quiet w-fit gap-2">
        <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
        {t("all")}
      </Link>
      {!event ? (
        <p role="status" className="glass-panel p-6">
          {t("unavailable")}
        </p>
      ) : (
        <article className="grid items-start gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
          {event.image && <img src={event.image} alt="" className="glass-panel max-h-[32rem] w-full object-cover" />}
          <div className={`glass-panel grid min-w-0 gap-4 p-6 sm:p-8 ${event.image ? "" : "lg:col-span-2"}`}>
            <h1 className="wrap-anywhere">{event.title}</h1>
            <p className="flex items-start gap-2 font-semibold">
              <CalendarDays className="mt-0.5 size-5 shrink-0" strokeWidth={1.5} aria-hidden />
              {eventWhen(event, locale)}
            </p>
            {(event.space_name || event.city || event.venue) && (
              <p className="flex items-start gap-2">
                <MapPin className="mt-0.5 size-5 shrink-0" strokeWidth={1.5} aria-hidden />
                <span>
                  <span className="block font-semibold">{[event.space_name, event.city].filter(Boolean).join(", ")}</span>
                  {event.venue}
                </span>
              </p>
            )}
            <div className="flex flex-wrap gap-2">
              {event.space_slug && (
                <Link href={`/spaces/${event.space_slug}`} className="btn">
                  {t("viewSpace")}
                </Link>
              )}
              {event.link && (
                <a href={event.link} target="_blank" rel="noopener noreferrer" className="btn-quiet">
                  {t("register")}
                </a>
              )}
            </div>
            <SafeHtml html={event.html} />
            <Showcase title={event.title} video={event.youtube} photos={event.photos} />
          </div>
        </article>
      )}
    </div>
  );
}
