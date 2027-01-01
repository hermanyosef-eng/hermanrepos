import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerEvents } from "./OwnerEvents";

export const generateMetadata = guardedTitle("ownerEvents", "owner");

export default async function OwnerEventsPage() {
  await requireAccess("owner");
  return <OwnerEvents />;
}
