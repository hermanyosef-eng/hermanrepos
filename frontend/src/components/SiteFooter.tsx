import Link from "next/link";
import { useTranslations } from "next-intl";
import { INFO_SLUGS } from "@/lib/infoPages";

export function SiteFooter() {
  const t = useTranslations();
  return (
    <footer className="px-3 pb-4 sm:px-6 xl:px-0">
      <div className="glass-panel mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-x-6 gap-y-3 px-6 py-4">
        <p>{t("footer.tagline")}</p>
        <nav aria-label={t("footer.label")} className="-mx-3 flex flex-wrap gap-1">
          {[
            ...INFO_SLUGS.map((s) => ({ href: `/info/${s}`, label: t(`footer.${s}`) })).toSpliced(1, 0, { href: "/help", label: t("footer.help") }),
            { href: "/blog", label: t("meta.blog") },
          ].map((l) => (
            <Link
              key={l.href}
              href={l.href}
              className="rounded-full px-3 py-2 text-sm font-semibold transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
            >
              {l.label}
            </Link>
          ))}
        </nav>
      </div>
    </footer>
  );
}
