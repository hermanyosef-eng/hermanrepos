"use client";

import { ArrowRight, PartyPopper, Sparkles } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { canOwnSpaces } from "@/lib/roles";
import { useSession } from "@/lib/useSession";

const BUTTON = "inline-flex min-h-11 items-center gap-2 self-start justify-self-start rounded-full px-5 py-2 font-semibold transition-transform duration-300 after:absolute after:inset-0 after:rounded-[28px] group-hover:translate-x-1 motion-reduce:transform-none rtl:group-hover:-translate-x-1";

/** Dua ajakan di bagian atas halaman depan: jadi talent, dan mengajukan event (khusus space owner). */
export function HomePromos() {
  const t = useTranslations("landing");
  const session = useSession();
  // Mengajukan event perlu akun space owner, jadi yang belum diarahkan mendaftar dulu.
  const eventHref = canOwnSpaces(session?.user) ? "/owner/events" : session ? "/become-spaceowner" : "/register?intent=spaceowner";
  const cards = [
    { id: "talent", href: "/talent/register", icon: Sparkles, title: t("talentTitle"), body: t("talentBody"), action: t("talentCta"), tone: "bg-brand text-on-brand", button: "bg-on-brand text-brand" },
    { id: "event", href: eventHref, icon: PartyPopper, title: t("eventTitle"), body: t("eventBody"), action: t("eventCta"), tone: "bg-zinc-900 text-white dark:bg-zinc-100 dark:text-zinc-900", button: "bg-white text-zinc-900 dark:bg-zinc-900 dark:text-white" },
  ];
  return (
    <div className="grid gap-3 sm:gap-4 md:grid-cols-2">
      {cards.map((c) => (
        <section key={c.id} aria-labelledby={`promo-${c.id}`} className={`group relative grid min-h-56 content-between gap-6 overflow-hidden rounded-[28px] p-6 sm:p-8 ${c.tone}`}>
          <c.icon className="absolute -end-6 -top-6 size-40 opacity-15" strokeWidth={1.5} aria-hidden />
          <div className="relative grid gap-2">
            <h2 id={`promo-${c.id}`} className="text-2xl sm:text-3xl">
              {c.title}
            </h2>
            <p className="max-w-prose">{c.body}</p>
          </div>
          {/* Seluruh kartu bisa diklik. */}
          <Link href={c.href} prefetch={false} className={`${BUTTON} ${c.button}`}>
            {c.action}
            <ArrowRight className="size-4.5 rtl:rotate-180" strokeWidth={1.75} aria-hidden />
          </Link>
        </section>
      ))}
    </div>
  );
}
