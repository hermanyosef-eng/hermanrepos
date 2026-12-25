import { guardedTitle, requireAccess } from "@/lib/guard";
import { PagesAdmin } from "./PagesAdmin";

export const generateMetadata = guardedTitle("sitePages", "admin");

export default async function SitePagesPage() {
  await requireAccess("admin");
  return <PagesAdmin />;
}
