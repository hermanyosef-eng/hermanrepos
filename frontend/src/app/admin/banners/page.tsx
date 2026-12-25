import { guardedTitle, requireAccess } from "@/lib/guard";
import { BannersAdmin } from "./BannersAdmin";

export const generateMetadata = guardedTitle("adminBanners", "admin");

export default async function AdminBannersPage() {
  await requireAccess("admin");
  return <BannersAdmin />;
}
