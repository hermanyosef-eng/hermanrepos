import type { Metadata } from "next";
import Link from "next/link";
import { getLocale, getTranslations } from "next-intl/server";
import { TalentTabs } from "@/components/TalentTabs";
import { api } from "@/lib/api";
import { durationParts, EXPERIENCE_CATEGORIES, EXPERIENCE_MODES, type ExperienceCardData, type ExperienceList } from "@/lib/experience";
import { SYMBOL } from "@/lib/money";

export const dynamic = "force-dynamic";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("experience");
  return { title: t("title"), description: t("intro") };
}

export default async function ExperiencesPage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const params = await searchParams;
  const value = (key: string) => (typeof params[key] === "string" ? (params[key] as string).slice(0, 80) : "");
  const filters = Object.fromEntries(["q", "city", "category", "mode"].map((k) => [k, value(k)]).filter(([, v]) => v)) as Record<string, string>;
  const page = Math.max(1, Math.trunc(Number(value("page"))) || 1);
  const query = (n: number) => new URLSearchParams({ ...filters, ...(n > 1 && { page: String(n) }) }).toString();
  const [t, pager, locale, list] = await Promise.all([
    getTranslations("experience"),
    getTranslations("pager"),
    getLocale(),
    api<ExperienceList>(`/experiences?${query(page)}`).catch(() => null),
  ]);
  const items = list?.experiences ?? [];
  const pages = list?.total_pages ?? 0;

  // Harga termurah yang ditawarkan, dengan satuannya.
  const from = (x: ExperienceCardData) => {
    const open = x.open_price_per_person;
    const group = x.private_price_per_group;
    const perPerson = open !== null && (group === null || open <= group);
    return t(perPerson ? "fromPerson" : "fromGroup", { price: `${SYMBOL[x.currency]} ${(perPerson ? open! : group!).toLocaleString(locale)}` });
  };
  const duration = (minutes: number) => {
    const { h, m } = durationParts(minutes);
    return [h > 0 && t("hours", { count: h }), m > 0 && t("minutes", { count: m })].filter(Boolean).join(" ");
  };

  return (
    <div className="mx-auto grid w-full max-w-7xl grid-cols-1 gap-6 xl:px-6">
      <TalentTabs current="experiences" />
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div className="grid gap-2">
          <h1>{t("title")}</h1>
          <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("intro")}</p>
        </div>
      </header>
      {/* Form GET biasa: berfungsi tanpa JavaScript dan hasil filternya punya alamat sendiri. */}
      <form action="/experiences" className="grid grid-cols-2 items-end gap-2 lg:grid-cols-[2fr_1fr_1fr_1fr_auto]">
        <label className="field max-lg:col-span-2">
          {t("search")}
          <input type="search" name="q" defaultValue={filters.q} maxLength={80} className="glass-input" />
        </label>
        <label className="field">
          {t("city")}
          <select name="city" defaultValue={filters.city ?? ""} className="glass-input">
            <option value="">{t("all")}</option>
            {(list?.cities ?? []).map((city) => (
              <option key={city} value={city}>
                {city}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          {t("category")}
          <select name="category" defaultValue={filters.category ?? ""} className="glass-input">
            <option value="">{t("all")}</option>
            {EXPERIENCE_CATEGORIES.map((c) => (
              <option key={c} value={c}>
                {t(`category-${c}`)}
              </option>
            ))}
          </select>
        </label>
        <label className="field max-lg:col-span-2">
          {t("mode")}
          <select name="mode" defaultValue={filters.mode ?? ""} className="glass-input">
            <option value="">{t("all")}</option>
            {EXPERIENCE_MODES.map((m) => (
              <option key={m} value={m}>
                {t(`mode-${m}`)}
              </option>
            ))}
          </select>
        </label>
        <button className="btn-quiet min-h-11 max-lg:col-span-2">{t("find")}</button>
      </form>
      {list === null && (
        <p role="status" className="glass-panel p-5">
          {t("failed")}
        </p>
      )}
      {list !== null && items.length === 0 && <p className="glass-panel p-6">{t("empty")}</p>}
      <ul className="grid grid-cols-1 gap-x-5 gap-y-8 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {items.map((x) => (
          <li key={x.id}>
            <Link href={`/experiences/${x.slug}`} className="group grid gap-3">
              <span className="block aspect-[4/3] overflow-hidden rounded-2xl bg-zinc-200 dark:bg-zinc-800">
                {x.cover_image_url && (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img src={x.cover_image_url} alt="" loading="lazy" className="size-full object-cover transition-transform duration-500 group-hover:scale-105 motion-reduce:transition-none" />
                )}
              </span>
              <span className="grid gap-1.5">
                <span dir="auto" className="line-clamp-2 font-semibold group-hover:underline">
                  {x.title}
                </span>
                <span className="text-sm text-zinc-500 dark:text-zinc-400">
                  {x.city} · {duration(x.duration_minutes)}
                </span>
                <span className="flex flex-wrap gap-1">
                  {x.open_price_per_person !== null && <span className="badge-info">{t("mode-OPEN")}</span>}
                  {x.private_price_per_group !== null && <span className="badge-info">{t("mode-PRIVATE")}</span>}
                </span>
                <span className="text-sm font-semibold">{from(x)}</span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
      {pages > 1 && (
        <nav className="flex items-center justify-center gap-3" aria-label={pager("label")}>
          {page > 1 && (
            <Link href={`/experiences?${query(page - 1)}`} className="btn-quiet min-h-11">
              {pager("previous")}
            </Link>
          )}
          <span className="text-sm font-semibold">{pager("of", { page, pages })}</span>
          {page < pages && (
            <Link href={`/experiences?${query(page + 1)}`} className="btn-quiet min-h-11">
              {pager("next")}
            </Link>
          )}
        </nav>
      )}
    </div>
  );
}
