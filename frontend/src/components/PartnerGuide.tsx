"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { canOwnSpaces } from "@/lib/roles";
import { useSession } from "@/lib/useSession";
import { ECOSYSTEM_CARD, ECOSYSTEM_ICON, PARTNER_ROLES, type PartnerRole } from "./Ecosystem";

/** Langkah tiap jalur mitra, dengan tombol yang mengikuti status login. */
export function PartnerGuide({ selected }: { selected?: PartnerRole }) {
  const t = useTranslations("ecosystem");
  const session = useSession();
  const owner = canOwnSpaces(session?.user);
  // Menyewakan space dan mengajukan event sama-sama perlu akses space owner.
  const ownerHref = (page: string) => (owner ? page : session ? `/become-spaceowner?next=${page}` : "/register?intent=spaceowner");
  const href: Record<PartnerRole, string> = { space: ownerHref("/owner/spaces"), event: ownerHref("/owner/events"), talent: "/talent/register" };
  return (
    <ul className="grid grid-cols-1 gap-5 md:grid-cols-3">
      {PARTNER_ROLES.map(({ role, icon: Icon }) => (
        <li key={role} id={role} aria-current={selected === role ? "true" : undefined} className={`flex scroll-mt-28 flex-col gap-4 ${ECOSYSTEM_CARD} ${selected === role ? "border-brand dark:border-brand" : ""}`}>
          <span className={ECOSYSTEM_ICON}>
            <Icon className="size-5" strokeWidth={1.75} aria-hidden />
          </span>
          <h2 className="text-lg">{t(`${role}.title`)}</h2>
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t(`${role}.body`)}</p>
          <ol className="grid list-decimal gap-2 ps-5 text-sm">
            <li>{t(`${role}.step1`)}</li>
            <li>{t(`${role}.step2`)}</li>
            <li>{t(`${role}.step3`)}</li>
          </ol>
          {/* Disembunyikan sampai sesi terbaca, supaya space owner tidak sempat diarahkan mendaftar. */}
          <Link href={href[role]} prefetch={false} className={`btn mt-auto min-h-11 justify-center ${session === undefined ? "invisible" : ""}`}>
            {t(`${role}.cta`)}
          </Link>
        </li>
      ))}
    </ul>
  );
}
