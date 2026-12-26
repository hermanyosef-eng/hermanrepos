import { guardedTitle, requireAccess } from "@/lib/guard";
import { CareersAdmin } from "./CareersAdmin";

export const generateMetadata = guardedTitle("adminCareers", "admin");

export default async function AdminCareersPage() {
  await requireAccess("admin");
  return <CareersAdmin />;
}
