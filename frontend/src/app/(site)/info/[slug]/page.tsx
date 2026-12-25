import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { InfoArticle } from "@/components/InfoArticle";
import { getPageBySlug } from "@/lib/wordpress";

interface Props {
  params: Promise<{ slug: string }>;
}

const find = async (params: Props["params"]) => (await getPageBySlug((await params).slug)) ?? notFound();

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const page = await find(params);
  return { title: page.title, description: page.excerpt };
}

export default async function InfoPage({ params }: Props) {
  const [page, t] = await Promise.all([find(params), getTranslations("blog")]);
  return (
    <article className="mx-auto max-w-3xl">
      <InfoArticle title={page.title} html={page.html} lang={page.locale} />
      {page.slug === "faqs" && (
        <div className="glass-panel mt-4 flex flex-wrap items-center justify-between gap-4 p-6 sm:px-8">
          <p>{t("helpNote")}</p>
          <Link href="/help" className="btn">
            {t("helpAction")}
          </Link>
        </div>
      )}
    </article>
  );
}
