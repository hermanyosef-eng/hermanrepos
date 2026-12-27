import { guardedTitle, requireAccess } from "@/lib/guard";
import { CheckinSettings } from "./CheckinSettings";

export const generateMetadata = guardedTitle("ownerSpaceCheckin", "owner");

export default async function SpaceCheckinPage({ params }: { params: Promise<{ id: string }> }) {
  await requireAccess("owner");
  return <CheckinSettings id={(await params).id} />;
}
