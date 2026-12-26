import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { InfoArticle } from "@/components/InfoArticle";
import { PrivacyRights } from "@/components/PrivacyRights";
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
  const page = await find(params);
  return (
    <article className="mx-auto max-w-3xl">
      <InfoArticle title={page.title} html={page.html} lang={page.locale} />
      {(await params).slug === "privacy" && <PrivacyRights />}
    </article>
  );
}
