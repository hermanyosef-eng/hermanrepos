import { MapPin, UsersRound } from "lucide-react";
import type { Metadata } from "next";
import Link from "next/link";
import { getTranslations } from "next-intl/server";
import { CommunityCover } from "@/components/CommunityCover";
import { MemberFaces } from "@/components/MemberFaces";
import { api } from "@/lib/api";
import { COMMUNITY_CATEGORIES, type CommunityList } from "@/lib/community";

export const dynamic = "force-dynamic";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("community");
  return { title: t("title"), description: t("intro") };
}

export default async function CommunityPage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const params = await searchParams;
  const value = (key: string) => (typeof params[key] === "string" ? (params[key] as string).slice(0, 80) : "");
  const filters = Object.fromEntries(["q", "city", "category"].map((k) => [k, value(k)]).filter(([, v]) => v)) as Record<string, string>;
  const page = Math.max(1, Math.trunc(Number(value("page"))) || 1);
  const query = (n: number) => new URLSearchParams({ ...filters, ...(n > 1 && { page: String(n) }) }).toString();
  const [t, pager, list] = await Promise.all([getTranslations("community"), getTranslations("pager"), api<CommunityList>(`/communities?${query(page)}`).catch(() => null)]);
  const communities = list?.communities ?? [];
  const pages = list?.total_pages ?? 0;

  return (
    <div className="mx-auto grid w-full max-w-7xl grid-cols-1 gap-6 xl:px-6">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div className="grid gap-2">
          <h1>{t("title")}</h1>
          <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("intro")}</p>
        </div>
        <Link href="/community/create" prefetch={false} className="btn min-h-11">
          {t("create")}
        </Link>
      </header>
      {/* Form GET biasa: berfungsi tanpa JavaScript dan hasil filternya punya alamat sendiri. */}
      <form action="/community" className="grid grid-cols-2 items-end gap-2 lg:grid-cols-[2fr_1fr_1fr_auto]">
        <label className="field max-lg:col-span-2">
          {t("search")}
          <input type="search" name="q" defaultValue={filters.q} maxLength={80} className="glass-input" />
        </label>
        <label className="field">
          {t("city")}
          <select name="city" defaultValue={filters.city ?? ""} className="glass-input">
            <option value="">{t("allCities")}</option>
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
            <option value="">{t("allCategories")}</option>
            {COMMUNITY_CATEGORIES.map((c) => (
              <option key={c} value={c}>
                {t(`category-${c}`)}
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
      {list !== null && communities.length === 0 && <p className="glass-panel p-6">{t("empty")}</p>}
      <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {communities.map((c) => (
          <li key={c.id}>
            <Link href={`/community/${c.slug}`} className="group glass-panel flex h-full flex-col overflow-hidden rounded-[24px] transition-transform duration-300 hover:-translate-y-0.5">
              <CommunityCover url={c.cover_image_url} className="aspect-[4/3]" />
              <span className="grid flex-1 content-start gap-2 p-4">
                <span dir="auto" className="line-clamp-2 text-lg font-semibold">
                  {c.name}
                </span>
                <span className="flex items-center gap-1 text-sm text-zinc-500 dark:text-zinc-400">
                  <MapPin className="size-4 shrink-0" strokeWidth={1.5} aria-hidden />
                  <span className="truncate">
                    {c.city} · {t(`category-${c.category}`)}
                  </span>
                </span>
                <span className="flex flex-wrap items-center gap-2">
                  <MemberFaces community={c} />
                  <span className="badge-info flex w-fit items-center gap-1">
                    <UsersRound className="size-3.5" strokeWidth={1.75} aria-hidden />
                    {t("members", { count: c.member_count })}
                  </span>
                </span>
                <span className="mt-1 text-sm font-semibold group-hover:underline">
                  {t("view")}{" "}
                  <span aria-hidden className="inline-block rtl:rotate-180">
                    →
                  </span>
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
      {pages > 1 && (
        <nav className="flex items-center justify-center gap-3" aria-label={pager("label")}>
          {page > 1 && (
            <Link href={`/community?${query(page - 1)}`} className="btn-quiet min-h-11">
              {pager("previous")}
            </Link>
          )}
          <span className="text-sm font-semibold">{pager("of", { page, pages })}</span>
          {page < pages && (
            <Link href={`/community?${query(page + 1)}`} className="btn-quiet min-h-11">
              {pager("next")}
            </Link>
          )}
        </nav>
      )}
    </div>
  );
}
