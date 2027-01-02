import { requireLogin } from "@/lib/guard";
import { PRIVATE, titled } from "@/lib/meta";
import { TalentDashboard } from "../dashboard/TalentDashboard";

export const generateMetadata = async () => {
  await requireLogin("/talent/register");
  return titled("talentDashboard", PRIVATE)();
};

export default async function Page({ searchParams }: { searchParams: Promise<{ tab?: string }> }) {
  await requireLogin("/talent/register");
  return <TalentDashboard initialTab={(await searchParams).tab} />;
}
