import { guardedTitle, requireAccess } from "@/lib/guard";
import { PayoutQueue } from "./PayoutQueue";

export const generateMetadata = guardedTitle("adminPayouts", "admin");

export default async function PayoutQueuePage() {
  await requireAccess("admin");
  return <PayoutQueue />;
}
