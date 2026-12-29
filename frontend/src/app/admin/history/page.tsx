import { HistoryView } from "@/components/HistoryView";
import { guardedTitle, requireAccess } from "@/lib/guard";

export const generateMetadata = guardedTitle("history", "admin");

export default async function AdminHistoryPage() {
  await requireAccess("admin");
  return <HistoryView />;
}
