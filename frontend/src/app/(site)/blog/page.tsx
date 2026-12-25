import type { Metadata } from "next";
import Link from "next/link";
import { getTranslations } from "next-intl/server";
import { PostMeta } from "@/components/PostMeta";
import { getPosts } from "@/lib/wordpress";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("meta");
  return { title: t("blog"), description: t("blogDescription") };
}

export default async function BlogPage({ searchParams }: { searchParams: Promise<{ page?: string }> }) {
  const page = Math.max(1, Math.trunc(Number((await searchParams).page)) || 1);
  const { posts, totalPages } = await getPosts(page);
  const [t, meta] = await Promise.all([getTranslations("blog"), getTranslations("meta")]);
  return (
    <>
      <h1>{t("title")}</h1>
      <p className="mt-3 mb-6 text-lg">{meta("blogDescription")}</p>
      {posts.length === 0 && (
        <p className="glass-panel p-6">
          {t("emptyPage")}{" "}
          <Link href="/blog" className="font-semibold underline underline-offset-4">
            {t("latest")}
          </Link>
        </p>
      )}
      <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {posts.map((p) => (
          <li key={p.slug}>
            <Link
              href={`/blog/${p.slug}`}
              className="glass-panel flex h-full flex-col overflow-hidden transition-all duration-300 hover:bg-white/85 active:scale-[0.98] dark:hover:bg-zinc-800/70"
            >
              {p.image && <img src={p.image.url} alt={p.image.alt} loading="lazy" className="aspect-video w-full object-cover" />}
              <div className="grid content-start gap-3 p-6">
                <PostMeta post={p} />
                <h2 className="wrap-anywhere">{p.title}</h2>
                <p className="line-clamp-3">{p.excerpt}</p>
              </div>
            </Link>
          </li>
        ))}
      </ul>
      {totalPages > 1 && (
        <nav aria-label={t("pages")} className="mt-6 flex items-center justify-center gap-4">
          {page > 1 && (
            <Link href={`/blog?page=${page - 1}`} className="btn-quiet">
              {t("newer")}
            </Link>
          )}
          <span>
            {t("page", { page, total: totalPages })}
          </span>
          {page < totalPages && (
            <Link href={`/blog?page=${page + 1}`} className="btn-quiet">
              {t("older")}
            </Link>
          )}
        </nav>
      )}
    </>
  );
}
