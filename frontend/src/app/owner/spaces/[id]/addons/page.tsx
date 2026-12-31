import { guardedTitle, requireAccess } from "@/lib/guard";
import { SpaceAddons } from "./SpaceAddons";

export const generateMetadata = guardedTitle("ownerSpaceAddons", "owner");

export default async function SpaceAddonsPage({ params }: { params: Promise<{ id: string }> }) {
  await requireAccess("owner");
  return <SpaceAddons id={(await params).id} />;
}
