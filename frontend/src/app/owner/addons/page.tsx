import { guardedTitle, requireAccess } from "@/lib/guard";
import { Catalog } from "./Catalog";

export const generateMetadata = guardedTitle("ownerAddons", "owner");

export default async function OwnerAddonsPage() {
  await requireAccess("owner");
  return <Catalog />;
}
