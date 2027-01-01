import { guardedTitle, requireAccess } from "@/lib/guard";
import { CommunityStudio } from "./CommunityStudio";

export const generateMetadata = guardedTitle("communityCreate", "member");

export default async function Page() {
  await requireAccess("member");
  return <CommunityStudio />;
}
