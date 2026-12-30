import { CalendarDays } from "lucide-react";
import Link from "next/link";
import { getLocale, getTranslations } from "next-intl/server";
import { EventCard } from "@/components/EventCard";
import { getEvents } from "@/lib/events";
import { titled } from "@/lib/meta";

export const generateMetadata = titled("events");

const pageHref = (page: number, date: string) => {
  const query = new URLSearchParams({ ...(date && { date }), ...(page > 1 && { page: String(page) }) }).toString();
  return query ? `/events?${query}` : "/events";
};

export default async function EventsPage({ searchParams }: { searchParams: Promise<{ page?: string; date?: string }> }) {
  const params = await searchParams;
  const page = Math.max(1, Math.trunc(Number(params.page)) || 1);
  const date = /^\d{4}-\d{2}-\d{2}$/.test(params.date ?? "") ? (params.date as string) : "";
  const [t, pager, locale, list] = await Promise.all([getTranslations("events"), getTranslations("pager"), getLocale(), getEvents({ page, date })]);
  const events = list?.events ?? [];
  const pages = list?.total_pages ?? 0;
  return (
    <div className="grid grid-cols-1 gap-6">
      <header className="grid gap-2">
        <h1>{t("title")}</h1>
        <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("intro")}</p>
      </header>
      {/* Form GET biasa: berfungsi tanpa JavaScript dan hasilnya punya alamat sendiri. */}
      <form action="/events" className="flex flex-wrap items-end gap-2">
        <label className="field">
          {t("date")}
          <input type="date" name="date" required defaultValue={date} className="glass-input" />
        </label>
        <button className="btn min-h-11">{t("show")}</button>
        {date && (
          <Link href="/events" className="btn-quiet min-h-11">
            {t("allDates")}
          </Link>
        )}
      </form>
      {events.length === 0 ? (
        <section className="glass-panel grid justify-items-center gap-3 p-8 text-center">
          <CalendarDays className="size-10 text-zinc-500 dark:text-zinc-400" strokeWidth={1.5} aria-hidden />
          <p role="status">{t(!list ? "unavailable" : date ? "noneOnDate" : "none")}</p>
        </section>
      ) : (
        <ul className="grid gap-4 lg:grid-cols-2">
          {events.map((e) => (
            <li key={e.slug}>
              <EventCard event={e} locale={locale} pinnedLabel={t("pinned")} />
            </li>
          ))}
        </ul>
      )}
      {pages > 1 && (
        <nav aria-label={pager("label")} className="flex flex-wrap items-center justify-center gap-2">
          {page > 1 && (
            <Link href={pageHref(page - 1, date)} className="btn-quiet min-h-11">
              {pager("previous")}
            </Link>
          )}
          {Array.from({ length: pages }, (_, i) => i + 1).map((n) => (
            <Link key={n} href={pageHref(n, date)} aria-current={n === page ? "page" : undefined} className={`${n === page ? "btn" : "btn-quiet"} min-h-11 min-w-11 tabular-nums`}>
              {n}
            </Link>
          ))}
          {page < pages && (
            <Link href={pageHref(page + 1, date)} className="btn-quiet min-h-11">
              {pager("next")}
            </Link>
          )}
        </nav>
      )}
    </div>
  );
}
