import { ArrowLeft, ExternalLink, MapPin } from "lucide-react";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { cache } from "react";
import { TalentBadge } from "@/components/TalentBadge";
import { TalentScore } from "@/components/TalentScore";
import { api, ApiError } from "@/lib/api";
import type { TalentDetail } from "@/lib/talent";
import { TalentActions } from "./TalentActions";

interface Props {
  params: Promise<{ slug: string }>;
}

const load = cache(async (slug: string) => {
  try {
    return await api<TalentDetail>(`/talents/${encodeURIComponent(slug)}`);
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) notFound();
    throw err;
  }
});

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const talent = await load((await params).slug);
  return { title: talent.name, description: talent.headline };
}

export default async function TalentPage({ params }: Props) {
  const [talent, t] = await Promise.all([load((await params).slug), getTranslations("talent")]);
  return (
    <article className="grid grid-cols-1 gap-6">
      <Link href="/talent" className="btn-quiet min-h-11 gap-2 justify-self-start">
        <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.5} aria-hidden />
        {t("all")}
      </Link>
      <div className="grid gap-6 lg:grid-cols-[1.4fr_1fr] lg:items-start">
        <div className="grid min-w-0 gap-4">
          <div className="glass-panel grid gap-4 p-6">
            <div className="flex flex-wrap items-center gap-4">
              <img src={talent.photo_url} alt="" className="size-28 rounded-[24px] object-cover" />
              <div className="grid min-w-0 gap-1">
                <h1 dir="auto" className="wrap-anywhere">
                  {talent.name} {talent.verified && <TalentBadge className="size-7" />}
                </h1>
                <p dir="auto">{talent.headline}</p>
                <TalentScore talent={talent} />
                <p className="text-sm">{talent.categories.map((c) => t(`category-${c}`)).join(", ")}</p>
                <p className="flex items-center gap-1 text-sm text-zinc-600 dark:text-zinc-300">
                  <MapPin className="size-4 shrink-0" strokeWidth={1.5} aria-hidden />
                  {talent.cities.join(", ")}
                </p>
              </div>
            </div>
            {talent.bio && <p dir="auto" className="whitespace-pre-line wrap-anywhere">{talent.bio}</p>}
          </div>
          {talent.certificates.length > 0 && (
            <section className="grid gap-3">
              <h2>{t("certificates")}</h2>
              <ul className="glass-panel grid gap-2 p-5">
                {talent.certificates.map((c) => (
                  <li key={c.id} dir="auto" className="wrap-anywhere">
                    <span className="font-semibold">{c.title}</span> · {c.issuer}
                  </li>
                ))}
              </ul>
            </section>
          )}
          {talent.portfolio.length > 0 && (
            <section className="grid gap-3">
              <h2>{t("portfolio")}</h2>
              <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                {talent.portfolio.map((item) => (
                  <li key={item.id}>
                    <a
                      href={item.media_url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className={item.media_type === "LINK" ? "glass-panel flex aspect-square flex-col items-center justify-center gap-2 p-3 text-center" : "block"}
                    >
                      {item.media_type === "IMAGE" ? (
                        <img src={item.media_url} alt={item.caption} loading="lazy" className="aspect-square w-full rounded-2xl object-cover" />
                      ) : (
                        <>
                          <ExternalLink className="size-6" strokeWidth={1.5} aria-hidden />
                          <span className="line-clamp-3 text-sm wrap-anywhere">{item.caption || item.media_url.replace("https://", "")}</span>
                        </>
                      )}
                    </a>
                  </li>
                ))}
              </ul>
            </section>
          )}
          <section className="grid gap-3">
            <h2>{t("reviews")}</h2>
            {talent.reviews.length === 0 ? (
              <p className="glass-panel p-5">{t("noReviews")}</p>
            ) : (
              <ul className="glass-panel divide-y divide-zinc-900/10 px-5 dark:divide-white/10">
                {talent.reviews.map((r) => (
                  <li key={`${r.name}:${r.updated_at}`} className="grid gap-1 py-4">
                    <p className="font-semibold">
                      <span dir="auto">{r.name}</span> · <span aria-label={t("stars", { count: r.rating })}>{"★".repeat(r.rating)}{"☆".repeat(5 - r.rating)}</span>
                    </p>
                    {r.comment && <p dir="auto" className="whitespace-pre-line wrap-anywhere">{r.comment}</p>}
                    <p className="text-sm text-zinc-500 dark:text-zinc-400">{r.updated_at.slice(0, 10)}</p>
                  </li>
                ))}
              </ul>
            )}
            <p className="text-sm text-zinc-600 dark:text-zinc-400">{t("pointsRule")}</p>
          </section>
        </div>
        <div className="lg:sticky lg:top-24">
          <TalentActions talent={talent} />
        </div>
      </div>
    </article>
  );
}
