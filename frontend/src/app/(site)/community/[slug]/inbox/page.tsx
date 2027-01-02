import Link from "next/link";
import { getTranslations } from "next-intl/server";
import { guardedTitle, requireAccess } from "@/lib/guard";
import { GroupInbox } from "./GroupInbox";

export const generateMetadata = guardedTitle("community", "member");

export default async function CommunityInboxPage({ params }: { params: Promise<{ slug: string }> }) {
  await requireAccess("member");
  const [{ slug }, t] = await Promise.all([params, getTranslations("community")]);
  return (
    <div className="mx-auto grid w-full max-w-3xl grid-cols-1 gap-5">
      <h1>{t("inboxTitle")}</h1>
      <GroupInbox slug={slug} />
      <Link href={`/community/${slug}`} className="w-fit font-semibold underline underline-offset-4">
        {t("openPage")}
      </Link>
    </div>
  );
}
