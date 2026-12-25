import { guardedTitle, requireAccess } from "@/lib/guard";
import { BlogAdmin } from "./BlogAdmin";

export const generateMetadata = guardedTitle("blogEditor", "admin");

export default async function BlogAdminPage() {
  await requireAccess("admin");
  return <BlogAdmin />;
}
