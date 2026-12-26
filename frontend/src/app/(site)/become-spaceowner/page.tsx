import { redirect } from "next/navigation";
import { getViewer, guardedTitle, requireAccess } from "@/lib/guard";
import { canOwnSpaces } from "@/lib/roles";
import { safeNext } from "@/lib/safeNext";
import { Onboarding } from "../owner/onboarding/Onboarding";

export const generateMetadata = guardedTitle("ownerOnboarding", "member");

/** Upgrade customer menjadi space owner. Yang sudah punya aksesnya langsung ke daftar space. */
export default async function BecomeSpaceownerPage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  await requireAccess("member");
  if (canOwnSpaces((await getViewer()) ?? undefined)) redirect("/owner/spaces");
  return <Onboarding next={safeNext((await searchParams).next) ?? "/owner/spaces"} />;
}
