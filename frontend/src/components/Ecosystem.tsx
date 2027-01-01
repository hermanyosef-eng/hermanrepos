import { Building2, CalendarDays, Sparkles } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";

/** Tiga jalur mitra; dipakai di halaman utama dan /become-a-partner. */
export const PARTNER_ROLES = [
  { role: "space", icon: Building2 },
  { role: "event", icon: CalendarDays },
  { role: "talent", icon: Sparkles },
] as const;

export type PartnerRole = (typeof PARTNER_ROLES)[number]["role"];

export const ECOSYSTEM_CARD =
  "rounded-2xl border border-zinc-200 bg-white p-6 transition-all duration-300 hover:-translate-y-1 hover:border-brand hover:shadow-[0_12px_32px_rgba(0,0,0,0.06)] motion-reduce:transform-none dark:border-white/10 dark:bg-zinc-900 dark:hover:border-brand";

export const ECOSYSTEM_ICON = "grid size-11 place-items-center rounded-xl bg-purple-50 text-purple-600 dark:bg-white/10 dark:text-brand";

export function Ecosystem() {
  const t = useTranslations("ecosystem");
  return (
    <section aria-labelledby="ecosystem" className="grid gap-5 py-6 sm:py-10">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="grid gap-2">
          <p className="text-xs font-bold tracking-widest text-purple-600 uppercase dark:text-brand">{t("eyebrow")}</p>
          <h2 id="ecosystem" className="max-w-2xl text-2xl sm:text-3xl">
            {t("headline")}
          </h2>
        </div>
        <Link href="/become-a-partner" className="inline-flex min-h-11 items-center gap-1.5 text-sm font-semibold underline-offset-4 hover:underline">
          {t("howItWorks")}
          <span aria-hidden className="rtl:rotate-180">
            →
          </span>
        </Link>
      </div>
      <ul className="grid grid-cols-1 gap-5 md:grid-cols-3">
        {PARTNER_ROLES.map(({ role, icon: Icon }) => (
          <li key={role}>
            <Link href={`/become-a-partner?role=${role}`} className={`group flex h-full flex-col gap-4 ${ECOSYSTEM_CARD}`}>
              <span className={ECOSYSTEM_ICON}>
                <Icon className="size-5" strokeWidth={1.75} aria-hidden />
              </span>
              <h3 className="text-lg">{t(`${role}.title`)}</h3>
              <p className="text-sm text-zinc-600 dark:text-zinc-300">{t(`${role}.body`)}</p>
              <span className="mt-auto flex items-center gap-1.5 pt-2 text-sm font-semibold group-hover:text-purple-600 dark:group-hover:text-brand">
                {t(`${role}.cta`)}
                <span aria-hidden className="rtl:rotate-180">
                  →
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
