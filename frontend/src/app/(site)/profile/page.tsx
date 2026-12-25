import { guardedTitle, requireAccess } from "@/lib/guard";
import { ProfileSettings } from "./ProfileSettings";

export const generateMetadata = guardedTitle("profile", "member");

export default async function ProfilePage() {
  await requireAccess("member");
  return <ProfileSettings />;
}
