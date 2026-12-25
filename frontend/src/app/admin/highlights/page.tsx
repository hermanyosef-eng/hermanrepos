import { guardedTitle, requireAccess } from "@/lib/guard";
import { LandingAdmin } from "./LandingAdmin";

export const generateMetadata = guardedTitle("adminHighlights", "admin");

export default async function AdminHighlightsPage() {
  await requireAccess("admin");
  return <LandingAdmin />;
}
