import { guardedTitle, requireAccess } from "@/lib/guard";
import { TaxAdmin } from "./TaxAdmin";

export const generateMetadata = guardedTitle("adminTax", "admin");

export default async function AdminTaxPage() {
  await requireAccess("admin");
  return <TaxAdmin />;
}
