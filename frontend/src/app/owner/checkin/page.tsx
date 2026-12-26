import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerCheckin } from "./OwnerCheckin";

export const generateMetadata = guardedTitle("ownerCheckin", "owner");

export default async function OwnerCheckinPage() {
  await requireAccess("owner");
  return <OwnerCheckin />;
}
