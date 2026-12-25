import { guardedTitle, requireAccess } from "@/lib/guard";
import { MySpaces } from "./MySpaces";

export const generateMetadata = guardedTitle("ownerSpaces", "owner");

export default async function OwnerSpacesPage() {
  await requireAccess("owner");
  return <MySpaces />;
}
