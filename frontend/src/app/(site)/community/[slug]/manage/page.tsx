import { guardedTitle, requireAccess } from "@/lib/guard";
import { CommunityPanel } from "./CommunityPanel";

export const generateMetadata = guardedTitle("community", "member");

export default async function CommunityManagePage({ params }: { params: Promise<{ slug: string }> }) {
  await requireAccess("member");
  return <CommunityPanel slug={(await params).slug} />;
}
