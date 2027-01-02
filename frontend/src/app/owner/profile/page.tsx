import { ProfileSettings } from "@/components/profile/ProfileSettings";
import { guardedTitle, requireAccess } from "@/lib/guard";

export const generateMetadata = guardedTitle("ownerProfile", "partner");

export default async function OwnerProfilePage() {
  await requireAccess("partner");
  return <ProfileSettings mode="owner" />;
}
