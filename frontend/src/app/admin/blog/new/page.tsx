import { guardedTitle, requireAccess } from "@/lib/guard";
import { PostEditor } from "../PostEditor";

export const generateMetadata = guardedTitle("blogNew", "admin");

export default async function NewPostPage() {
  await requireAccess("admin");
  return <PostEditor />;
}
