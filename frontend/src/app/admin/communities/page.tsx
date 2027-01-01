import { guardedTitle, requireAccess } from "@/lib/guard";
import { CommunitiesAdmin } from "./CommunitiesAdmin";

export const generateMetadata = guardedTitle("adminCommunities", "admin");

export default async function Page() {
  await requireAccess("admin");
  return <CommunitiesAdmin />;
}
