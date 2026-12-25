import { ProfileSettings } from "@/components/profile/ProfileSettings";
import { guardedTitle, requireAccess } from "@/lib/guard";

export const generateMetadata = guardedTitle("profileSecurity", "owner");

export default async function OwnerProfilePage() {
  await requireAccess("owner");
  return <ProfileSettings mode="owner" />;
}
