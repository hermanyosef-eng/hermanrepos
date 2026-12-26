import { guardedTitle, requireAccess } from "@/lib/guard";
import { AdminAnalytics } from "./AdminAnalytics";

export const generateMetadata = guardedTitle("adminAnalytics", "admin");

export default async function AdminAnalyticsPage() {
  await requireAccess("admin");
  return <AdminAnalytics />;
}
