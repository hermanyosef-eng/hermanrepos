import { ProfileSettings } from "@/components/profile/ProfileSettings";
import { guardedTitle, requireAccess } from "@/lib/guard";

export const generateMetadata = guardedTitle("profileSecurity", "admin");

export default async function AdminProfilePage() {
  await requireAccess("admin");
  return <ProfileSettings mode="admin" />;
}
