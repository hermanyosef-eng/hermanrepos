import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerEvents } from "./OwnerEvents";

export const generateMetadata = guardedTitle("ownerEvents", "events");

export default async function OwnerEventsPage() {
  await requireAccess("events");
  return <OwnerEvents />;
}
