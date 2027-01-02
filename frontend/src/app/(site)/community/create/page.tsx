import { requireLogin } from "@/lib/guard";
import { PRIVATE, titled } from "@/lib/meta";
import { CommunityStudio } from "./CommunityStudio";

export const generateMetadata = async () => {
  await requireLogin("/community/create");
  return titled("communityCreate", PRIVATE)();
};

export default async function Page() {
  await requireLogin("/community/create");
  return <CommunityStudio />;
}
