import { CalendarDays } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { eventWhen, type LockinEvent } from "@/lib/events";

export interface Work {
  slug: string;
  name: string;
  media_url: string;
  caption: string;
}

function Heading({ id, title, href, more }: { id: string; title: string; href: string; more: string }) {
  return (
    <div className="flex flex-wrap items-baseline justify-between gap-3">
      <h2 id={id}>{title}</h2>
      <Link href={href} className="font-semibold underline underline-offset-4">
        {more}
      </Link>
    </div>
  );
}

const PHOTO = "size-full object-cover transition-transform duration-500 group-hover:scale-[1.02] motion-reduce:transform-none";
const CAPTION = "absolute inset-x-0 bottom-0 grid bg-linear-to-t from-black/85 via-black/55 to-transparent p-4 pt-14 text-white";

/** Karya portofolio talent; foto pertama lebih besar. */
export function HomeTalents({ works }: { works: Work[] }) {
  const t = useTranslations("landing");
  if (works.length === 0) return null;
  return (
    <section aria-labelledby="home-talents" className="grid gap-4">
      <Heading id="home-talents" title={t("talents")} href="/talent" more={t("allTalents")} />
      <ul className="grid auto-rows-[14rem] grid-flow-dense grid-cols-2 gap-3 sm:auto-rows-[18rem] sm:gap-4 lg:grid-cols-4">
        {works.map((w, i) => (
          <li key={w.slug} className={i === 0 ? "col-span-2 row-span-2" : ""}>
            <Link href={`/talent/${w.slug}`} className="group relative block size-full overflow-hidden rounded-[24px] bg-zinc-200 dark:bg-zinc-800">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={w.media_url} alt={w.caption} loading="lazy" className={PHOTO} />
              <span className={CAPTION}>
                <span dir="auto" className="truncate font-semibold">
                  {w.name}
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}

export function HomeEvents({ events, locale }: { events: LockinEvent[]; locale: string }) {
  const t = useTranslations("landing");
  if (events.length === 0) return null;
  return (
    <section aria-labelledby="home-events" className="grid gap-4">
      <Heading id="home-events" title={t("events")} href="/events" more={t("allEvents")} />
      <ul className="grid gap-3 sm:grid-cols-2 sm:gap-4 lg:grid-cols-4">
        {events.map((e) => (
          <li key={e.slug}>
            <Link href={`/events/${e.slug}`} className="group relative block aspect-[4/5] overflow-hidden rounded-[24px] bg-zinc-800">
              {e.image ? (
                // eslint-disable-next-line @next/next/no-img-element
                <img src={e.image} alt="" loading="lazy" className={PHOTO} />
              ) : (
                <CalendarDays className="absolute start-1/2 top-1/3 size-10 -translate-x-1/2 text-white/70 rtl:translate-x-1/2" strokeWidth={1.5} aria-hidden />
              )}
              <span className={CAPTION}>
                <span dir="auto" className="line-clamp-2 text-lg font-semibold">
                  {e.title}
                </span>
                <span className="text-sm">{eventWhen(e, locale)}</span>
                <span dir="auto" className="truncate text-sm">
                  {e.city}
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
