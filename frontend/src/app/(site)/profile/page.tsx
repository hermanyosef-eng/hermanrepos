import { redirect } from "next/navigation";
import { ProfileSettings } from "@/components/profile/ProfileSettings";
import { getViewer, guardedTitle, requireAccess } from "@/lib/guard";
import { isAdmin } from "@/lib/roles";

export const generateMetadata = guardedTitle("profile", "member");

export default async function ProfilePage() {
  await requireAccess("member");
  if (isAdmin((await getViewer())?.role)) redirect("/admin/profile");
  return <ProfileSettings mode="customer" />;
}
