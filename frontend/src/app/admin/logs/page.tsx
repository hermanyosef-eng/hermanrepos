import { guardedTitle, requireAccess } from "@/lib/guard";
import { SystemLogs } from "./SystemLogs";

export const generateMetadata = guardedTitle("adminLogs", "admin");

export default async function AdminLogsPage() {
  await requireAccess("admin");
  return <SystemLogs />;
}
