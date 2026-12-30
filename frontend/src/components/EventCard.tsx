import { CalendarDays, MapPin, Pin } from "lucide-react";
import Link from "next/link";
import { eventWhen, type LockinEvent } from "@/lib/events";

/** Kartu memanjang: poster di kiri, informasi di kanan. */
export function EventCard({ event, locale, pinnedLabel }: { event: LockinEvent; locale: string; pinnedLabel: string }) {
  return (
    <Link href={`/events/${event.slug}`} className="glass-panel flex h-full min-h-40 overflow-hidden transition-all duration-300 hover:bg-white/85 active:scale-[0.99] dark:hover:bg-zinc-800/70">
      {event.image ? (
        <img src={event.image} alt="" loading="lazy" className="w-28 shrink-0 object-cover sm:w-40" />
      ) : (
        <span className="grid w-28 shrink-0 place-items-center bg-zinc-900/[0.06] sm:w-40 dark:bg-white/10">
          <CalendarDays className="size-8" strokeWidth={1.5} aria-hidden />
        </span>
      )}
      <span className="grid min-w-0 content-center gap-1.5 p-4">
        {event.pinned && (
          <span className="badge-info flex w-fit items-center gap-1">
            <Pin className="size-3.5" aria-hidden />
            {pinnedLabel}
          </span>
        )}
        <h2 className="line-clamp-2 text-lg wrap-anywhere">{event.title}</h2>
        <span className="text-sm font-semibold">{eventWhen(event, locale)}</span>
        {(event.space_name || event.city || event.venue) && (
          <span className="flex items-start gap-1 text-sm text-zinc-600 dark:text-zinc-300">
            <MapPin className="mt-0.5 size-4 shrink-0" strokeWidth={1.5} aria-hidden />
            <span className="line-clamp-2">{[event.space_name, event.city].filter(Boolean).join(", ") || event.venue}</span>
          </span>
        )}
      </span>
    </Link>
  );
}
