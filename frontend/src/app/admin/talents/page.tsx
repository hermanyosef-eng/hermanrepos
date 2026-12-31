import { guardedTitle, requireAccess } from "@/lib/guard";
import { TalentsAdmin } from "./TalentsAdmin";

export const generateMetadata = guardedTitle("adminTalents", "admin");

export default async function AdminTalentsPage() {
  await requireAccess("admin");
  return <TalentsAdmin />;
}
