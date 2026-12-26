import { ProfileSettings } from "@/components/profile/ProfileSettings";
import { getViewer, guardedTitle, requireAccess } from "@/lib/guard";
import { isAdmin } from "@/lib/roles";

export const generateMetadata = guardedTitle("profile", "member");

/** Profil akun untuk semua role. Nama toko diatur di /owner/profile. */
export default async function ProfilePage() {
  await requireAccess("member");
  const admin = isAdmin((await getViewer())?.role);
  if (admin) await requireAccess("admin"); // co_admin menyelesaikan password dan identitasnya dulu.
  return <ProfileSettings mode={admin ? "admin" : "customer"} />;
}
