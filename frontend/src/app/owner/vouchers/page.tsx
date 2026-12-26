import { guardedTitle, requireAccess } from "@/lib/guard";
import { OwnerVouchers } from "./OwnerVouchers";

export const generateMetadata = guardedTitle("ownerVouchers", "owner");

export default async function OwnerVouchersPage() {
  await requireAccess("owner");
  return <OwnerVouchers />;
}
