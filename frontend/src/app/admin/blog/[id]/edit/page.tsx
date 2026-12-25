import { guardedTitle, requireAccess } from "@/lib/guard";
import { PostEditor } from "../../PostEditor";

export const generateMetadata = guardedTitle("blogEdit", "admin");

export default async function EditPostPage({ params }: { params: Promise<{ id: string }> }) {
  await requireAccess("admin");
  return <PostEditor id={(await params).id} />;
}
