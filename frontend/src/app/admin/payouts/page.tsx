import { guardedTitle, requireAccess } from "@/lib/guard";
import { PayoutTabs } from "./PayoutTabs";

export const generateMetadata = guardedTitle("adminPayouts", "admin");

export default async function PayoutQueuePage() {
  await requireAccess("admin");
  return <PayoutTabs />;
}
