import { MapPin, UsersRound } from "lucide-react";
import Link from "next/link";
import { getLocale, getTranslations } from "next-intl/server";
import { TalentBadge } from "@/components/TalentBadge";
import { TalentScore } from "@/components/TalentScore";
import { TalentTabs } from "@/components/TalentTabs";
import { api } from "@/lib/api";
import { titled } from "@/lib/meta";
import { SYMBOL } from "@/lib/money";
import { TALENT_CATEGORIES, type TalentCardData } from "@/lib/talent";

export const generateMetadata = titled("talent");

type Params = Partial<Record<"category" | "city" | "min_price" | "max_price" | "page", string>>;

export default async function TalentDirectoryPage({ searchParams }: { searchParams: Promise<Params> }) {
  const params = await searchParams;
  const page = Math.max(1, Math.trunc(Number(params.page)) || 1);
  const filters = Object.fromEntries(Object.entries(params).filter(([key, value]) => key !== "page" && value)) as Record<string, string>;
  const query = (n: number) => new URLSearchParams({ ...filters, ...(n > 1 && { page: String(n) }) }).toString();
  const [t, pager, locale, list] = await Promise.all([
    getTranslations("talent"),
    getTranslations("pager"),
    getLocale(),
    api<{ talents: TalentCardData[]; total_pages: number }>(`/talents?${query(page)}`).catch(() => null),
  ]);
  const talents = list?.talents ?? [];
  const pages = list?.total_pages ?? 0;
  const money = (card: TalentCardData) => `${SYMBOL[card.currency]} ${card.price_from.toLocaleString(locale)}`;
  return (
    <div className="grid grid-cols-1 gap-6">
      <TalentTabs current="talent" />
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div className="grid gap-2">
          <h1>{t("title")}</h1>
          <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("intro")}</p>
        </div>
        <Link href="/talent/register" className="btn-quiet min-h-11">
          {t("join")}
        </Link>
      </header>
      {/* Form GET biasa: berfungsi tanpa JavaScript dan hasil filternya punya alamat sendiri. */}
      <form action="/talent" className="grid grid-cols-2 items-end gap-2 lg:grid-cols-5">
        <label className="field">
          {t("category")}
          <select name="category" defaultValue={params.category ?? ""} className="glass-input">
            <option value="">{t("allCategories")}</option>
            {TALENT_CATEGORIES.map((c) => (
              <option key={c} value={c}>
                {t(`category-${c}`)}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          {t("city")}
          <input name="city" defaultValue={params.city} maxLength={60} className="glass-input" />
        </label>
        <label className="field">
          {t("minPrice")}
          <input type="number" name="min_price" min={0} defaultValue={params.min_price} className="glass-input" />
        </label>
        <label className="field">
          {t("maxPrice")}
          <input type="number" name="max_price" min={0} defaultValue={params.max_price} className="glass-input" />
        </label>
        <button className="btn col-span-2 min-h-11 lg:col-span-1">{t("search")}</button>
      </form>
      {talents.length === 0 ? (
        <section className="glass-panel grid justify-items-center gap-3 p-8 text-center">
          <UsersRound className="size-10 text-zinc-500 dark:text-zinc-400" strokeWidth={1.5} aria-hidden />
          <p role="status">{t(list ? "none" : "unavailable")}</p>
        </section>
      ) : (
        <ul className="grid grid-cols-2 gap-3 sm:gap-4 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {talents.map((card) => (
            <li key={card.slug}>
              <Link href={`/talent/${card.slug}`} className="glass-panel group flex h-full flex-col overflow-hidden rounded-[24px] transition-transform duration-300 hover:-translate-y-0.5">
                <img src={card.photo_url} alt="" loading="lazy" className="aspect-[3/4] w-full object-cover" />
                <span className="grid min-w-0 content-start gap-1 p-3 sm:p-4">
                  <span className="flex min-w-0 items-center gap-1">
                    <span dir="auto" className="truncate text-lg font-bold">{card.name}</span>
                    {card.verified && <TalentBadge />}
                  </span>
                  <TalentScore talent={card} />
                  <span className="truncate text-sm">{card.categories.map((c) => t(`category-${c}`)).join(", ")}</span>
                  <span className="flex items-center gap-1 text-sm text-zinc-600 dark:text-zinc-300">
                    <MapPin className="size-4 shrink-0" strokeWidth={1.5} aria-hidden />
                    <span className="truncate">{card.cities.join(", ")}</span>
                  </span>
                  <span className="font-semibold tabular-nums">{t("from", { price: money(card) })}</span>
                  {card.availability === "FULL" && <span className="badge-info justify-self-start">{t("full")}</span>}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
      {pages > 1 && (
        <nav aria-label={pager("label")} className="flex flex-wrap items-center justify-center gap-2">
          {Array.from({ length: pages }, (_, i) => i + 1).map((n) => (
            <Link key={n} href={`/talent?${query(n)}`} aria-current={n === page ? "page" : undefined} className={`${n === page ? "btn" : "btn-quiet"} min-h-11 min-w-11 tabular-nums`}>
              {n}
            </Link>
          ))}
        </nav>
      )}
    </div>
  );
}
