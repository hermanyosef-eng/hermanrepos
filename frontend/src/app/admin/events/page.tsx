import { guardedTitle, requireAccess } from "@/lib/guard";
import { AdminEvents } from "./AdminEvents";

export const generateMetadata = guardedTitle("adminEvents", "admin");

export default async function AdminEventsPage() {
  await requireAccess("admin");
  return <AdminEvents />;
}
