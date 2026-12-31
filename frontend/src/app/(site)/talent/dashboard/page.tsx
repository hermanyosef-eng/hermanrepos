import { guardedTitle, requireAccess } from "@/lib/guard";
import { TalentDashboard } from "../dashboard/TalentDashboard";

export const generateMetadata = guardedTitle("talentDashboard", "member");

export default async function Page({ searchParams }: { searchParams: Promise<{ tab?: string }> }) {
  await requireAccess("member");
  return <TalentDashboard initialTab={(await searchParams).tab} />;
}
