import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerFinance } from "./OwnerFinance";

export const generateMetadata = guardedTitle("ownerFinance", "partner");

export default async function OwnerFinancePage() {
  await requireAccess("partner");
  return <OwnerFinance />;
}
