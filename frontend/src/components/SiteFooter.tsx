import Link from "next/link";
import { useTranslations } from "next-intl";

const LINKS = [
  { href: "/info/about-us", label: "footer.about-us" },
  { href: "/help", label: "footer.help" },
  { href: "/info/contact", label: "footer.contact" },
  { href: "/info/faqs", label: "footer.faqs" },
  { href: "/careers", label: "footer.career" },
  { href: "/experiences", label: "meta.experiences" },
  { href: "/talent", label: "meta.talent" },
  { href: "/community", label: "meta.community" },
  { href: "/info/privacy", label: "footer.privacy" },
  { href: "/blog", label: "meta.blog" },
] as const;

export function SiteFooter() {
  const t = useTranslations();
  return (
    <footer className="px-3 pb-4 sm:px-6 xl:px-0">
      <div className="glass-panel mx-auto flex max-w-[88rem] flex-wrap items-center justify-between gap-x-6 gap-y-3 px-6 py-4">
        <p>{t("footer.tagline")}</p>
        <nav aria-label={t("footer.label")} className="-mx-3 flex flex-wrap gap-1">
          {LINKS.map((l) => (
            <Link
              key={l.href}
              href={l.href}
              className="rounded-full px-3 py-2 text-sm font-semibold transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
            >
              {t(l.label)}
            </Link>
          ))}
        </nav>
      </div>
    </footer>
  );
}
