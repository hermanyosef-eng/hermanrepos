import { guardedTitle, requireAccess } from "@/lib/guard";
import { CategoriesAdmin } from "./CategoriesAdmin";

export const generateMetadata = guardedTitle("adminCategories", "admin");

export default async function AdminCategoriesPage() {
  await requireAccess("admin");
  return <CategoriesAdmin />;
}
