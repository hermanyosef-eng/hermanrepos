import { useTimeZone } from "next-intl";
import { useFormat } from "@/lib/format";
import type { WpPost } from "@/lib/wordpress";

export function PostMeta({ post }: { post: WpPost }) {
  const f = useFormat();
  return (
    <p className="flex flex-wrap items-center gap-3 text-sm">
      {post.category && <span className="font-semibold">{post.category}</span>}
      <time className="text-zinc-500 dark:text-zinc-400" dateTime={post.date}>{f.articleDate(post.date, useTimeZone())}</time>
    </p>
  );
}
