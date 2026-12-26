import { guardedTitle, requireAccess } from "@/lib/guard";
import { ReportsAdmin } from "./ReportsAdmin";

export const generateMetadata = guardedTitle("adminReports", "admin");

export default async function AdminReportsPage() {
  await requireAccess("admin");
  return <ReportsAdmin />;
}
