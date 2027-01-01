import { guardedTitle, requireAccess } from "@/lib/guard";
import { JoinCommunity } from "./JoinCommunity";

export const generateMetadata = guardedTitle("communityJoin", "member");

export default async function Page({ searchParams }: { searchParams: Promise<{ code?: string }> }) {
  await requireAccess("member");
  const { code } = await searchParams;
  return <JoinCommunity code={typeof code === "string" ? code : ""} />;
}
