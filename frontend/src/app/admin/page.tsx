import { guardedTitle, requireAccess } from "@/lib/guard";
import { Overview } from "./Overview";

export const generateMetadata = guardedTitle("adminOverview", "admin");

export default async function AdminOverviewPage() {
  await requireAccess("admin");
  return <Overview />;
}
