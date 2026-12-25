import { guardedTitle, requireAccess } from "@/lib/guard";
import { SpaceForm } from "../../SpaceForm";

export const generateMetadata = guardedTitle("ownerSpaceEdit", "owner");

export default async function EditSpacePage({ params }: { params: Promise<{ id: string }> }) {
  await requireAccess("owner");
  return <SpaceForm id={(await params).id} />;
}
