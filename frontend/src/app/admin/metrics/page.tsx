import { guardedTitle, requireAccess } from "@/lib/guard";
import { SystemMetrics } from "./SystemMetrics";

export const generateMetadata = guardedTitle("adminMetrics", "admin");

export default async function AdminMetricsPage() {
  await requireAccess("admin");
  return <SystemMetrics />;
}
