import { CalendarDays, DoorOpen, Route, UsersRound } from "lucide-react";
import Link from "next/link";
import { getTranslations } from "next-intl/server";

const ITEMS = [
  { key: "space", href: "/explore", Icon: DoorOpen },
  { key: "event", href: "/events", Icon: CalendarDays },
  { key: "experience", href: "/experiences", Icon: Route },
  { key: "community", href: "/community", Icon: UsersRound },
] as const;

/** Bedanya space, event, experience, dan komunitas dalam satu pandangan. */
export async function WhatYouCanDo() {
  const t = await getTranslations("landing");
  return (
    <ul className="grid grid-cols-2 gap-3 lg:grid-cols-4">
      {ITEMS.map(({ key, href, Icon }) => (
        <li key={key}>
          <Link href={href} className="glass-panel flex h-full flex-col gap-1 p-4">
            <Icon className="size-5 text-brand" strokeWidth={1.75} aria-hidden />
            <span className="font-semibold">{t(`what-${key}`)}</span>
            <span className="text-sm text-zinc-500 dark:text-zinc-400">{t(`what-${key}-text`)}</span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
