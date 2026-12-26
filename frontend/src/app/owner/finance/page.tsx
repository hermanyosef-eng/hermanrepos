import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerFinance } from "./OwnerFinance";

export const generateMetadata = guardedTitle("ownerFinance", "owner");

export default async function OwnerFinancePage() {
  await requireAccess("owner");
  return <OwnerFinance />;
}
