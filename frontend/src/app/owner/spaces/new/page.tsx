import { guardedTitle, requireAccess } from "@/lib/guard";
import { SpaceForm } from "../SpaceForm";

export const generateMetadata = guardedTitle("ownerSpaceNew", "owner");

export default async function NewSpacePage() {
  await requireAccess("owner");
  return <SpaceForm />;
}
