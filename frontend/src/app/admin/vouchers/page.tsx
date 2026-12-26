import { guardedTitle, requireAccess } from "@/lib/guard";
import { VouchersAdmin } from "./VouchersAdmin";

export const generateMetadata = guardedTitle("adminVouchers", "admin");

export default async function AdminVouchersPage() {
  await requireAccess("admin");
  return <VouchersAdmin />;
}
