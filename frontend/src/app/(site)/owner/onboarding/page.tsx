import { redirect } from "next/navigation";
import { getViewer, guardedTitle, requireAccess } from "@/lib/guard";
import { canOwnSpaces, isAdmin } from "@/lib/roles";
import { Onboarding } from "./Onboarding";

export const generateMetadata = guardedTitle("ownerVerification", "member");

/** Verifikasi identitas dan rekening untuk yang sudah menjadi space owner. Customer diarahkan ke halaman upgrade. */
export default async function OnboardingPage() {
  await requireAccess("member");
  const viewer = await getViewer();
  if (isAdmin(viewer?.role)) redirect("/admin/verify-identity");
  if (!canOwnSpaces(viewer ?? undefined)) redirect("/become-spaceowner");
  return <Onboarding />;
}
