import { HistoryView } from "@/components/HistoryView";
import { guardedTitle, requireAccess } from "@/lib/guard";

export const generateMetadata = guardedTitle("history", "member");

export default async function HistoryPage() {
  await requireAccess("member");
  return <HistoryView />;
}
