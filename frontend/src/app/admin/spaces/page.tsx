import { guardedTitle, requireAccess } from "@/lib/guard";
import { SpacesAdmin } from "./SpacesAdmin";

export const generateMetadata = guardedTitle("adminSpaces", "admin");

export default async function AdminSpacesPage() {
  await requireAccess("admin");
  return <SpacesAdmin />;
}
