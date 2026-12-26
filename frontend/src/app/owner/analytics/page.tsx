import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerAnalytics } from "./OwnerAnalytics";

export const generateMetadata = guardedTitle("ownerAnalytics", "owner");

export default async function OwnerAnalyticsPage() {
  await requireAccess("owner");
  return <OwnerAnalytics />;
}
