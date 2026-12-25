import { redirect } from "next/navigation";
import { getViewer, guardedTitle, requireAccess } from "@/lib/guard";
import { isAdmin } from "@/lib/roles";
import { safeNext } from "@/lib/safeNext";
import { Onboarding } from "./Onboarding";

export const generateMetadata = guardedTitle("ownerOnboarding", "member");

// Di luar app/owner karena halaman itu hanya untuk yang sudah menjadi space owner.
export default async function OnboardingPage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  await requireAccess("member");
  if (isAdmin((await getViewer())?.role)) redirect("/admin/verify-identity");
  return <Onboarding next={safeNext((await searchParams).next) ?? "/owner/dashboard"} />;
}
