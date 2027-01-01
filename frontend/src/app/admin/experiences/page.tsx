import { guardedTitle, requireAccess } from "@/lib/guard";
import { AdminExperiences } from "./AdminExperiences";

export const generateMetadata = guardedTitle("adminExperiences", "admin");

export default async function Page() {
  await requireAccess("admin");
  return <AdminExperiences />;
}
