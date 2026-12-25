import { guardedTitle, requireAccess } from "@/lib/guard";
import { PendingRefunds } from "./PendingRefunds";

export const generateMetadata = guardedTitle("adminCancellations", "admin");

export default async function AdminCancellationsPage() {
  await requireAccess("admin");
  return <PendingRefunds />;
}
