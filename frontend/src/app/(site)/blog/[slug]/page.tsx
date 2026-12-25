import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { PostMeta } from "@/components/PostMeta";
import { getPostBySlug } from "@/lib/wordpress";

interface Props {
  params: Promise<{ slug: string }>;
}

const find = async (params: Props["params"]) => (await getPostBySlug((await params).slug)) ?? notFound();

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const post = await find(params);
  return { title: post.title, description: post.excerpt };
}

export default async function PostPage({ params }: Props) {
  const [post, t] = await Promise.all([find(params), getTranslations("blog")]);
  return (
    <article className="mx-auto max-w-3xl">
      <Link href="/blog" className="btn-quiet mb-6">
        {t("all")}
      </Link>
      <PostMeta post={post} />
      <h1 className="mt-3 wrap-anywhere">{post.title}</h1>
      {post.image && <img src={post.image.url} alt={post.image.alt} className="mt-6 aspect-video w-full rounded-[24px] object-cover" />}
      <div className="glass-panel mt-6 p-6 sm:p-8">
        <div dir="auto" className="rich-text" dangerouslySetInnerHTML={{ __html: post.html }} />
      </div>
    </article>
  );
}
